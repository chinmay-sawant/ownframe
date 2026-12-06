package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"sort"
	"testing"
	"time"
)

// TestSpeechLive speaks through the real voice of the machine. It makes sound
// and takes a few seconds, so it only runs when OWNFRAME_SPEECH_LIVE is set:
//
//	OWNFRAME_SPEECH_LIVE=1 go test -run TestSpeechLive$ -v ./examples/blinkless-all
func TestSpeechLive(t *testing.T) {
	if os.Getenv("OWNFRAME_SPEECH_LIVE") == "" {
		t.Skip("set OWNFRAME_SPEECH_LIVE=1 to speak through this machine's voice")
	}

	s := newSpeechSession(speechRealEnv())
	t.Log(s.Status())

	if !s.Ready() {
		t.Skip("no voice on this machine")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// The voice alone must give audio before anything is played.
	d := s.detected()

	pcm, err := d.Renderer.Render(ctx, "Chapter 12 begins", speechVoiceOf(speechPlanOf(map[string]string{}, nil, false, speechSampleText)))
	if err != nil {
		t.Fatalf("%s did not render: %v", d.Renderer.Name(), err)
	}

	t.Logf("%s rendered %.0f ms of audio at %d Hz", d.Renderer.Name(), pcm.ms(), pcm.Rate)

	if pcm.ms() < 300 {
		t.Fatalf("only %.0f ms of audio for a sentence", pcm.ms())
	}

	// Then the whole path: pause, cue, words, balance, played.
	for _, id := range []string{"sp-rest-4", "sp-bal-1"} {
		sc, err := speechScriptFor(ctx, id)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf("playing %s", id)

		start := time.Now()

		err = s.speak(ctx, sc, func(info speakInfo) {
			t.Logf("%s: audio ready after %s, %.0f ms long", id, time.Since(start).Round(time.Millisecond), info.TotalMs)
		})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
}

// TestSpeechLiveWAV writes the WAV that the Play button of one example plays to
// the file named by OWNFRAME_SPEECH_WAV_OUT, so a silent machine can be told from
// a silent file:
//
//	OWNFRAME_SPEECH_WAV_OUT=/tmp/clip.wav go test -run TestSpeechLiveWAV$ -v ./examples/blinkless-all
func TestSpeechLiveWAV(t *testing.T) {
	out := os.Getenv("OWNFRAME_SPEECH_WAV_OUT")
	if out == "" {
		t.Skip("set OWNFRAME_SPEECH_WAV_OUT to a file name to keep the clip")
	}

	s := newSpeechSession(speechRealEnv())
	if !s.Ready() {
		t.Skip("no voice on this machine")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	sc, err := speechScriptFor(ctx, "sp-cue-1")
	if err != nil {
		t.Fatal(err)
	}

	samples, _, err := speechMixSegs(ctx, s.detected().Renderer, sc)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("%d samples, %.0f ms, peak %.0f of %d", len(samples), frames(samples), maxAbs(samples), 1<<15)

	if err = os.WriteFile(out, speechWAV(samples), 0o600); err != nil { //nolint:gosec // dev-only dump to a path the developer names
		t.Fatal(err)
	}
}

// memoRenderer remembers what the real voice said, so examples that share their
// words and voice are rendered once.
type memoRenderer struct {
	speechRenderer
	seen map[string]speechPCM
}

func (m *memoRenderer) Render(ctx context.Context, text string, v speechVoiceParams) (speechPCM, error) {
	key := fmt.Sprintf("%q %+v", text, v)
	if pcm, ok := m.seen[key]; ok {
		return pcm, nil
	}

	pcm, err := m.speechRenderer.Render(ctx, text, v)
	if err == nil {
		m.seen[key] = pcm
	}

	return pcm, err
}

// TestSpeechLiveAllExamples mixes every example of the tab, and its nested
// child, through the real voice and checks the audio. With OWNFRAME_SPEECH_LIVE=play
// it also plays each one, which takes several minutes:
//
//	OWNFRAME_SPEECH_LIVE=1 go test -run TestSpeechLiveAllExamples -v ./examples/blinkless-all
//	OWNFRAME_SPEECH_LIVE=play go test -run TestSpeechLiveAllExamples -timeout 30m -v ./examples/blinkless-all
func TestSpeechLiveAllExamples(t *testing.T) {
	mode := os.Getenv("OWNFRAME_SPEECH_LIVE")
	if mode == "" {
		t.Skip("set OWNFRAME_SPEECH_LIVE=1 (or play) to run every example through this machine's voice")
	}

	s := newSpeechSession(speechRealEnv())
	if !s.Ready() {
		t.Skip("no voice on this machine")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()

	d := s.detected()
	r := &memoRenderer{speechRenderer: d.Renderer, seen: map[string]speechPCM{}}

	rows := make([]string, 0, len(speechCases()))
	for row := range speechCases() {
		rows = append(rows, row)
	}

	sort.Strings(rows)

	played, voices := 0, map[string]string{}

	for _, row := range rows {
		for _, c := range speechCases()[row] {
			ids := []string{c.ID}
			if c.Child {
				ids = append(ids, c.ID+"-child")
			}

			for _, id := range ids {
				sc, err := speechScriptFor(ctx, id)
				if err != nil {
					t.Errorf("%s: %v", id, err)

					continue
				}

				out, _, err := speechMixSegs(ctx, r, sc)
				if err != nil {
					t.Errorf("%s (%s): %v", id, row, err)

					continue
				}

				checkLiveClip(ctx, t, r, id, row, sc, out)

				if who := speechVoiceUsed(r); sc.Voice.Voices != nil && who != "" {
					voices[id] = who
				}

				if mode == "play" && !sc.Skipped {
					if err = s.Speak(ctx, sc); err != nil {
						t.Errorf("%s played badly: %v", id, err)
					}

					played++
				}
			}
		}
	}

	t.Logf("%d clips rendered with %s; %d played", len(r.seen), d.Renderer.Name(), played)

	for _, id := range []string{"sp-fam-0", "sp-fam-1", "sp-fam-2"} {
		t.Logf("voice-family example %s spoke with %q", id, voices[id])
	}
}

// speechVoiceUsed is the voice the renderer reports it spoke with last.
func speechVoiceUsed(r *memoRenderer) string {
	if v, ok := r.speechRenderer.(interface{ LastVoice() string }); ok {
		return v.LastVoice()
	}

	return ""
}

// checkLiveClip checks one mixed example against what its style says.
func checkLiveClip(ctx context.Context, t *testing.T, r speechRenderer, id, row string, sc speechScript, out []int16) {
	t.Helper()

	if sc.Skipped {
		if len(out) != 0 {
			t.Errorf("%s is skipped but has %d samples", id, len(out))
		}

		return
	}

	if len(out) == 0 || peakOf(out, 0) == 0 && peakOf(out, 1) == 0 && sc.Voice.Volume != 0 {
		t.Errorf("%s (%s) mixed to silence", id, row)

		return
	}

	left, right := peakOf(out, 0), peakOf(out, 1)

	switch {
	case sc.Voice.Volume == 0 && (left != 0 || right != 0):
		t.Errorf("%s has voice-volume:silent but a peak of %v and %v", id, left, right)
	case sc.Voice.Balance == -speechBalanceLimit && sc.has(stepSay) && right != 0 && !sc.has(stepCue):
		t.Errorf("%s has voice-balance:left but the right channel peaks at %v", id, right)
	case sc.Voice.Balance == speechBalanceLimit && sc.has(stepSay) && left != 0 && !sc.has(stepCue):
		t.Errorf("%s has voice-balance:right but the left channel peaks at %v", id, left)
	}

	if sc.Voice.DurationSet && sc.Voice.DurationMs > 0 {
		// The engine speaks only so fast or so slow, so a duration may be as near as it
		// gets. It must be nearer than the words at normal speed, and it is when the
		// engine can reach it.
		plain := sc.Voice
		plain.Rate, plain.DurationSet = 1, false

		base, err := speechRenderFit(ctx, r, sc.sayText(), plain)
		if err != nil {
			t.Errorf("%s: %v", id, err)

			return
		}

		got := frames(out)
		t.Logf("%s: voice-duration %.0f ms -> clip %.0f ms (normal speed %.0f ms)", id, sc.Voice.DurationMs, got, base.ms())

		if math.Abs(got-sc.Voice.DurationMs) > math.Abs(base.ms()-sc.Voice.DurationMs) {
			t.Errorf("%s: voice-duration %.0f ms is further away (%.0f ms) than normal speed (%.0f ms)", id, sc.Voice.DurationMs, got, base.ms())
		}
	}
}

func peakOf(out []int16, channel int) float64 {
	p := 0.0
	for i := channel; i < len(out); i += 2 {
		p = math.Max(p, math.Abs(float64(out[i])))
	}

	return p
}

// TestSpeechLiveSync plays one example and prints, in Unix milliseconds, when
// the playhead thinks the sound starts and ends, so the times can be set beside
// what an output meter on the machine saw:
//
//	OWNFRAME_SPEECH_SYNC=sp-cue-1 go test -run TestSpeechLiveSync$ -v ./examples/blinkless-all
func TestSpeechLiveSync(t *testing.T) {
	id := os.Getenv("OWNFRAME_SPEECH_SYNC")
	if id == "" {
		t.Skip("set OWNFRAME_SPEECH_SYNC to the id of an example to play")
	}

	s := newSpeechSession(speechRealEnv())
	if !s.Ready() {
		t.Skip("no voice on this machine")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	sc, err := speechScriptFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}

	var (
		info  speakInfo
		first time.Time
		calls int
	)

	began := time.Now()

	if err = s.speak(ctx, sc, func(i speakInfo) {
		if calls == 0 {
			first = i.Start
		}

		calls++
		info = i
	}); err != nil {
		t.Fatal(err)
	}

	ended := time.Now()

	t.Logf("click %d", began.UnixMilli())
	t.Logf("playhead start %d (%d ms after click); first guess %d; %d clock updates", info.Start.UnixMilli(), info.Start.Sub(began).Milliseconds(), first.UnixMilli(), calls)
	t.Logf("playhead end   %d", info.Start.Add(time.Duration(info.TotalMs*float64(time.Millisecond))).UnixMilli())
	t.Logf("player exited  %d (%d ms after click)", ended.UnixMilli(), ended.Sub(began).Milliseconds())
	t.Logf("audio length %.0f ms", info.TotalMs)

	at := 0.0

	for _, g := range info.Segs {
		t.Logf("step audio %5.0f-%5.0f ms  (plan %5.0f ms)  = %d to %d", at, at+g.RealMs, g.PlanMs,
			info.Start.UnixMilli()+int64(at), info.Start.UnixMilli()+int64(at+g.RealMs))

		at += g.RealMs
	}
}
