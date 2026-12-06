package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chinmay-sawant/ownframe"
)

// speechSession plays the scripts of the Speech and aural tab. It finds the
// speech engine of the machine once, on the first click or the first draw, and
// plays one script at a time: starting a script stops the one still playing.

// speechPrefix starts the data-action of a Play button; the case id follows.
const speechPrefix = "speech-play:"

// speechStopAction is the data-action of the Stop button.
const speechStopAction = "speech-stop"

// speechPhase is how far the playback of the last click has got.
type speechPhase int

const (
	phaseIdle      speechPhase = iota // nothing was started, or it was stopped
	phasePreparing                    // the voice is making the audio
	phasePlaying                      // the player has the audio
	phaseDone                         // it played to the end
	phaseFailed                       // it did not play; Err says why
)

// speechTarget says what a playback is for, so the page can show it: the
// example whose box is lit and whose playhead moves, and the status line that
// reports on it. An empty Case has no box to light.
type speechTarget struct {
	ID     string // the id of the button that started it
	Case   string // the id of the example's case box
	Title  string
	Engine string // the id of the row's status line
}

// speechState is a snapshot of the playback the session is on. The page reads
// it on every frame to move the playhead; Gen changes whenever a playback
// starts or stops.
type speechState struct {
	Gen     int
	Target  speechTarget
	Phase   speechPhase
	Started time.Time // when the sound starts, the player's start-up included
	TotalMs float64   // how long the audio lasts
	Segs    []speechSeg
	Err     string
	Voice   string // the voice that spoke, as the engine reports it
	Said    string // the words handed to the voice
}

type speechSession struct {
	env  speechEnv
	once sync.Once
	det  speechDetected

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
	gen    int
	state  speechState
	// logf reports an error of a playback that has no caller to return it to.
	logf func(format string, args ...any)
}

func newSpeechSession(env speechEnv) *speechSession {
	return &speechSession{env: env, logf: log.Printf}
}

func (s *speechSession) detected() speechDetected {
	s.once.Do(func() { s.det = speechDetect(s.env) })

	return s.det
}

// Ready reports whether this machine can speak.
func (s *speechSession) Ready() bool { return s.detected().Err == nil }

// Status is the line the tab shows above its Play buttons.
func (s *speechSession) Status() string {
	d := s.detected()
	if d.Err != nil {
		return "No voice on this machine: " + d.Err.Error() + ". The Play buttons do nothing."
	}

	own := d.Renderer.Honors()
	names := make([]string, 0, len(own))

	for k, ok := range own {
		if ok {
			names = append(names, k)
		}
	}

	sort.Strings(names)

	return fmt.Sprintf("Voice: %s on %s, played with %s (engine sets %s)",
		d.Renderer.Name(), s.env.GOOS, d.Player.Name, strings.Join(names, ", "))
}

// Speak mixes the script and plays it, returning when it has finished or ctx
// ends. A skipped element has nothing to play.
func (s *speechSession) Speak(ctx context.Context, sc speechScript) error {
	return s.speak(ctx, sc, nil)
}

// speakInfo is what the page needs to follow a sound: when it starts, how long
// it lasts and the length of each of its steps.
type speakInfo struct {
	Start   time.Time
	TotalMs float64
	Segs    []speechSeg
}

// speak is Speak that calls onPlay with the timing of the sound just before
// the player is run.
func (s *speechSession) speak(ctx context.Context, sc speechScript, onPlay func(speakInfo)) error {
	d := s.detected()
	if d.Err != nil {
		return d.Err
	}

	if len(sc.Steps) == 0 {
		return nil
	}

	samples, segs, err := speechMixSegs(ctx, d.Renderer, sc)
	if err != nil {
		return err
	}

	path, remove, err := s.env.TempFile(".wav")
	if err != nil {
		return err
	}

	defer remove()

	if err = os.WriteFile(path, speechWAV(samples), speechFileMode); err != nil { //nolint:gosec // path is the fresh os.CreateTemp file speechTempFile returns, not input
		return err
	}

	play := path
	if d.Player.wsl {
		if play, err = speechWslPath(ctx, s.env, path); err != nil {
			return err
		}
	}

	info := speakInfo{TotalMs: frames(samples), Segs: segs}

	announce := func(start time.Time) {
		info.Start = start

		if onPlay != nil {
			onPlay(info)
		}
	}

	cmd := d.Player.cmd(play)

	if d.Player.Marks {
		// The playhead follows the player: a position line says where the clip is
		// now, so the clip started that long ago. The media clock stands at 0 until
		// the sound has begun, and that is not a time to start from.
		cmd.OnLine = func(line string) {
			switch ms, isPos := strings.CutPrefix(line, speechPosPrefix); {
			case line == speechPlayMarker:
				announce(time.Now())
			case isPos:
				if pos, err := strconv.ParseFloat(strings.TrimSpace(ms), 64); err == nil && pos > 0 {
					announce(time.Now().Add(-time.Duration(pos * float64(time.Millisecond))))
				}
			}
		}
	} else {
		announce(time.Now().Add(d.Player.Latency))
	}

	_, err = s.env.Run(ctx, cmd)

	return err
}

// frames is the length of interleaved stereo samples in milliseconds.
func frames(samples []int16) float64 {
	return float64(len(samples)/speechChannels) / speechMixRate * speechMsPerSec
}

// voiceName is the voice the engine says it spoke with, empty when it does not say.
func (s *speechSession) voiceName() string {
	if r, ok := s.detected().Renderer.(interface{ LastVoice() string }); ok {
		return r.LastVoice()
	}

	return ""
}

// State is a snapshot of the playback the session is on.
func (s *speechSession) State() speechState {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.state
}

// update changes the state if the playback gen is still the current one.
func (s *speechSession) update(gen int, fn func(st *speechState)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state.Gen == gen {
		fn(&s.state)
	}
}

// Start plays the script in the background and stops whatever was playing.
func (s *speechSession) Start(ctx context.Context, target speechTarget, sc speechScript) {
	s.Stop()

	if !s.Ready() {
		s.logf("speech: %v", s.detected().Err)

		return
	}

	// The sound outlives the click that started it, so it keeps the values of
	// ctx and not its cancellation.
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})

	s.mu.Lock()
	s.gen++
	gen := s.gen
	s.state = speechState{Gen: gen, Target: target, Phase: phasePreparing, Said: sc.sayText()}
	s.cancel, s.done = cancel, done
	s.mu.Unlock()

	go func() {
		defer close(done)
		defer cancel()

		err := s.speak(ctx, sc, func(info speakInfo) {
			s.update(gen, func(st *speechState) {
				st.Phase, st.Started, st.TotalMs, st.Segs, st.Voice = phasePlaying, info.Start, info.TotalMs, info.Segs, s.voiceName()
			})
		})

		s.update(gen, func(st *speechState) {
			switch {
			case err != nil && !errors.Is(err, context.Canceled):
				st.Phase, st.Err = phaseFailed, err.Error()
			case ctx.Err() == nil:
				st.Phase, st.Voice = phaseDone, s.voiceName()
			}
		})

		if err != nil && !errors.Is(err, context.Canceled) {
			s.logf("speech: %v", err)
		}
	}()
}

// Stop ends the script that is playing and waits for it to let go of the
// audio device.
func (s *speechSession) Stop() {
	s.mu.Lock()
	cancel, done := s.cancel, s.done
	s.cancel, s.done = nil, nil
	s.gen++
	s.state = speechState{Gen: s.gen, Phase: phaseIdle}
	s.mu.Unlock()

	if cancel != nil {
		cancel()
		<-done
	}
}

// Wait returns when the script that is playing has finished. Tests use it.
func (s *speechSession) Wait() {
	s.mu.Lock()
	done := s.done
	s.mu.Unlock()

	if done != nil {
		<-done
	}
}

// speechCaseByID finds a case, and the cases of its row, by the id of its
// sample element. childID is true when id names the nested child.
func speechCaseByID(id string) (c speechCase, row []speechCase, child bool, ok bool) {
	want := strings.TrimSuffix(id, "-child")

	for _, cases := range speechCases() {
		for _, sc := range cases {
			if sc.ID == want {
				return sc, cases, want != id, true
			}
		}
	}

	return speechCase{}, nil, false, false
}

// speechScriptFor is the script of the sample element, or of its nested
// child, of the case with that id, read from the values the engine exported
// for the row's laid-out boxes.
func speechScriptFor(ctx context.Context, id string) (speechScript, error) {
	c, row, child, ok := speechCaseByID(id)
	if !ok {
		return speechScript{}, fmt.Errorf("no speech example %q", id)
	}

	m, err := speechLayout(ctx, row)
	if err != nil {
		return speechScript{}, err
	}

	plan, kid, ok := speechPlans(c, m)
	if !ok {
		return speechScript{}, fmt.Errorf("box %q missing", c.ID)
	}

	if child {
		if kid == nil {
			return speechScript{}, fmt.Errorf("example %q has no nested child", c.ID)
		}

		plan = *kid
	}

	return speechScriptOf(plan), nil
}

// speechSay writes msg into the status line engineID, so a press always
// shows something. page may be nil.
func (a *App) speechSay(ctx context.Context, page *ownframe.Page, engineID, msg string) {
	if page == nil {
		return
	}

	// An element that is not on the page, because another tab is open, is not an error.
	_ = page.PatchElement(ctx, engineID, ownframe.ElementEdit{Text: &msg})
}

// speechStereoAction is the data-action of the stereo check button; the id of
// the row's first example follows.
const speechStereoAction = "speech-stereo"

// handleSpeechAction handles the Play, Stop and stereo check buttons and says
// what it did in the status line of the row. page may be nil. It reports
// whether the action belonged to the speech tab.
func (a *App) handleSpeechAction(ctx context.Context, page *ownframe.Page, action string) (bool, error) {
	if rest, ok := strings.CutPrefix(action, speechStopAction); ok {
		a.speech.Stop()
		a.speechSay(ctx, page, strings.TrimPrefix(rest, ":")+"-engine", "Stopped. "+a.speech.Status())

		return true, nil
	}

	if first, ok := strings.CutPrefix(action, speechStereoAction+":"); ok {
		return true, a.startSpeech(ctx, page, speechTarget{ID: action, Title: "the left and right check", Engine: first + "-engine"}, speechStereoScript())
	}

	id, ok := strings.CutPrefix(action, speechPrefix)
	if !ok {
		return false, nil
	}

	c, row, child, found := speechCaseByID(id)
	if !found {
		return true, fmt.Errorf("no speech example %q", id)
	}

	sc, err := speechScriptFor(ctx, id)
	if err != nil {
		return true, err
	}

	title := c.Title
	if child {
		title = "nested child of " + c.Title
	}

	return true, a.startSpeech(ctx, page, speechTarget{ID: id, Case: c.ID, Title: title, Engine: row[0].ID + "-engine"}, sc)
}

// startSpeech plays sc for target, or says in the status line why it does not.
// Once the sound is playing the page tick (speechTick) reports on it.
func (a *App) startSpeech(ctx context.Context, page *ownframe.Page, t speechTarget, sc speechScript) error {
	switch {
	case !a.speech.Ready():
		a.speech.Start(ctx, t, sc) // logs why
		a.speechSay(ctx, page, t.Engine, "Cannot play: "+a.speech.Status())
	case sc.Skipped:
		a.speech.Stop()
		a.speechSay(ctx, page, t.Engine, "Nothing to play: speak skips this element, so its pauses and cues are skipped too. ("+speechShort(t.Title, speechTitleChars)+")")
	default:
		a.speech.Start(ctx, t, sc)
	}

	if page != nil {
		page.WantFrameAt(time.Now())
	}

	return nil
}

const speechFileMode = 0o600 // the temporary clip is private to the user
