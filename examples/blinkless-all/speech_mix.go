package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"math"
)

// This file mixes a speechScript into one stereo WAV. The speech engine only
// has to turn words into mono audio (speechRenderer). Everything the engine
// would do differently on each platform is done here instead, the same way
// everywhere: pauses and rests are silence, a cue is a tone, voice-volume is a
// gain, voice-balance pans the voice between the channels, and voice-duration
// makes the engine say the words again at the rate that fits.

const (
	speechMixRate    = 22050 // samples per second of the mixed audio
	speechPeak       = 0.9   // the voice is scaled to this peak before voice-volume
	speechCueFadeMs  = 10.0
	speechCueLowHz   = 440.0 // a cue's pitch is chosen from its name between these
	speechCueSpanHz  = 440.0
	speechCueLevel   = 0.5 // peak of a cue at 0 dB
	speechTickMs     = 30.0
	speechTickHz     = 1600.0
	speechTickLevel  = 0.3
	speechDurRounds  = 2 // how many times the engine is asked to fit the duration
	speechDurMinRate = 0.25
	speechDurMaxRate = 4.0
	speechDurSlackMs = 60.0 // a spoken length this close to voice-duration is good enough
	wavHeaderBytes   = 44
	wavFmtChunkBytes = 16
	wavPCM           = 1
	wavBits          = 16
	wavMaxSample     = 32767
)

// speechPCM is mono 16-bit audio.
type speechPCM struct {
	Rate    int
	Samples []int16
}

func (p speechPCM) ms() float64 {
	if p.Rate == 0 {
		return 0
	}

	return float64(len(p.Samples)) / float64(p.Rate) * speechMsPerSec
}

// speechRenderer turns words into audio on one platform.
type speechRenderer interface {
	// Name is what the status line shows, such as "espeak-ng".
	Name() string
	// Render speaks text with the voice and returns mono audio.
	Render(ctx context.Context, text string, v speechVoiceParams) (speechPCM, error)
	// Honors tells which voice properties the engine applies itself: rate,
	// pitch, range, stress and family. The mixer always applies volume,
	// balance, pause, rest, cue, speak, speak-as and duration.
	Honors() map[string]bool
}

// speechSeg is one step of a mixed clip: how long it sounds and how long the
// plan draws it.
type speechSeg struct {
	RealMs, PlanMs float64
}

// speechMix renders every step of the script and returns the stereo audio
// as little-endian 16-bit interleaved samples at speechMixRate.
func speechMix(ctx context.Context, r speechRenderer, s speechScript) ([]int16, error) {
	out, _, err := speechMixSegs(ctx, r, s)

	return out, err
}

// speechMixSegs is speechMix that also returns the length of every step.
func speechMixSegs(ctx context.Context, r speechRenderer, s speechScript) ([]int16, []speechSeg, error) {
	var (
		out  []int16
		segs []speechSeg
	)

	for _, st := range s.Steps {
		before := len(out)

		switch st.Kind {
		case stepGap:
			out = append(out, make([]int16, speechSamples(st.Ms)*speechChannels)...)
		case stepCue:
			out = append(out, speechCueAudio(st.Cue)...)
		case stepTick:
			out = append(out, speechTickAudio()...)
		case stepSay:
			v := s.Voice
			if st.Voice != nil {
				v = *st.Voice
			}

			pcm, err := speechRenderFit(ctx, r, st.Text, v)
			if err != nil {
				return nil, nil, err
			}

			out = append(out, speechPan(pcm, v.Volume, v.Balance)...)
		}

		segs = append(segs, speechSeg{RealMs: frames(out[before:]), PlanMs: st.PlanMs})
	}

	return out, segs, nil
}

// speechPlanMs maps a time into the sound onto the time the plan draws for
// it: inside a step the position moves in proportion, so the playhead is over
// the bar of the step that is sounding. A time past the end is the plan's end.
func speechPlanMs(segs []speechSeg, realMs float64) float64 {
	plan := 0.0

	for _, sg := range segs {
		if realMs < sg.RealMs {
			if sg.RealMs > 0 {
				plan += sg.PlanMs * math.Max(realMs, 0) / sg.RealMs
			}

			return plan
		}

		realMs -= sg.RealMs
		plan += sg.PlanMs
	}

	return plan
}

// speechRenderFit renders text and, when voice-duration is set, asks the
// engine again at the rate that makes the speech as long as the duration.
func speechRenderFit(ctx context.Context, r speechRenderer, text string, v speechVoiceParams) (speechPCM, error) {
	pcm, err := r.Render(ctx, text, v)
	if err != nil {
		return speechPCM{}, err
	}

	if len(pcm.Samples) == 0 {
		return speechPCM{}, errors.New("the speech engine returned no audio")
	}

	pcm = speechTrim(speechResample(pcm, speechMixRate))

	for i := 0; i < speechDurRounds && v.DurationSet && v.DurationMs > 0 && math.Abs(pcm.ms()-v.DurationMs) > speechDurSlackMs; i++ {
		v.Rate = math.Min(math.Max(v.Rate*pcm.ms()/v.DurationMs, speechDurMinRate), speechDurMaxRate)

		next, err := r.Render(ctx, text, v)
		if err != nil {
			return speechPCM{}, err
		}

		if len(next.Samples) == 0 {
			break
		}

		pcm = speechTrim(speechResample(next, speechMixRate))
	}

	return pcm, nil
}

const (
	speechTrimLevel  = 400.0 // samples quieter than this (about -38 dBFS) are silence at the edge of speech
	speechTrimLeadMs = 30.0  // silence kept before the first word, so its onset is not clipped
	speechTrimTailMs = 60.0  // silence kept after the last word, so its decay is not clipped
)

// speechTrim cuts the silence off both ends of speech, leaving a short margin.
// The Windows voice writes its audio with a fraction of a second of silence in
// front and up to a second behind it, which the playhead would otherwise travel
// across while nothing is said, ending well after the last word.
func speechTrim(p speechPCM) speechPCM {
	first, last := -1, -1

	for i, v := range p.Samples {
		if math.Abs(float64(v)) >= speechTrimLevel {
			if first < 0 {
				first = i
			}

			last = i
		}
	}

	if first < 0 { // all silence: kept as it is
		return p
	}

	from := max(first-speechSamples(speechTrimLeadMs), 0)
	to := min(last+1+speechSamples(speechTrimTailMs), len(p.Samples))

	return speechPCM{Rate: p.Rate, Samples: p.Samples[from:to]}
}

// speechSamples is the number of samples of ms milliseconds.
func speechSamples(ms float64) int {
	return int(math.Round(ms / speechMsPerSec * speechMixRate))
}

// speechCueAudio is the stereo tone of a cue. Its pitch comes from the cue's
// name, so in.wav and out.wav sound different, and its level from the cue's
// decibels. The engine does not load the file; the tone stands in for it.
func speechCueAudio(c speechCue) []int16 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(c.Name))

	freq := speechCueLowHz + float64(h.Sum32()%uint32(speechCueSpanHz))
	level := math.Min(speechCueLevel*math.Pow(10, c.DB/20), 1) //nolint:mnd // 20 log10 is the decibel definition
	n := speechSamples(speechCueMs)
	fade := speechSamples(speechCueFadeMs)
	out := make([]int16, n*speechChannels)

	for i := 0; i < n; i++ {
		env := 1.0
		if i < fade {
			env = float64(i) / float64(fade)
		} else if n-i < fade {
			env = float64(n-i) / float64(fade)
		}

		v := int16(math.Sin(2*math.Pi*freq*float64(i)/speechMixRate) * env * level * wavMaxSample)
		out[2*i], out[2*i+1] = v, v
	}

	return out
}

// speechTickAudio is the short click that marks the edges of a clip with
// silence at its start or end.
func speechTickAudio() []int16 {
	n := speechSamples(speechTickMs)
	out := make([]int16, n*speechChannels)

	for i := 0; i < n; i++ {
		env := 1 - float64(i)/float64(n)
		v := int16(math.Sin(2*math.Pi*speechTickHz*float64(i)/speechMixRate) * env * speechTickLevel * wavMaxSample)
		out[2*i], out[2*i+1] = v, v
	}

	return out
}

// speechPan scales the voice to volume percent of full scale and shares it
// between the channels: balance -100 is all left and 100 all right, and the
// far channel keeps 100 minus the distance percent, the same gains the
// balance meters of the tab draw.
func speechPan(p speechPCM, volume, balance float64) []int16 {
	peak := 0.0
	for _, s := range p.Samples {
		peak = math.Max(peak, math.Abs(float64(s)))
	}

	if peak == 0 {
		return make([]int16, len(p.Samples)*speechChannels)
	}

	gain := speechPeak * wavMaxSample / peak * math.Min(math.Max(volume, 0), speechPercent) / speechPercent
	left, right := 1.0, 1.0

	if balance > 0 {
		left = 1 - balance/speechBalanceLimit
	} else {
		right = 1 + balance/speechBalanceLimit
	}

	out := make([]int16, len(p.Samples)*speechChannels)
	for i, s := range p.Samples {
		out[2*i] = int16(float64(s) * gain * left)
		out[2*i+1] = int16(float64(s) * gain * right)
	}

	return out
}

// speechResample converts audio to rate with linear interpolation.
func speechResample(p speechPCM, rate int) speechPCM {
	if p.Rate == rate || p.Rate <= 0 || len(p.Samples) == 0 {
		p.Rate = rate

		return p
	}

	n := int(float64(len(p.Samples)) * float64(rate) / float64(p.Rate))
	out := make([]int16, n)

	for i := range out {
		pos := float64(i) * float64(p.Rate) / float64(rate)
		j := int(pos)
		frac := pos - float64(j)

		a := float64(p.Samples[j])
		b := a

		if j+1 < len(p.Samples) {
			b = float64(p.Samples[j+1])
		}

		out[i] = int16(a + (b-a)*frac)
	}

	return speechPCM{Rate: rate, Samples: out}
}

// speechWAV wraps interleaved stereo samples in a WAV file.
func speechWAV(samples []int16) []byte {
	const channels = 2

	dataBytes := len(samples) * 2 //nolint:mnd // two bytes per 16-bit sample
	buf := make([]byte, wavHeaderBytes, wavHeaderBytes+dataBytes)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(wavHeaderBytes-8+dataBytes)) //nolint:gosec // bounded by the length of one spoken element
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], wavFmtChunkBytes)
	binary.LittleEndian.PutUint16(buf[20:], wavPCM)
	binary.LittleEndian.PutUint16(buf[22:], channels)
	binary.LittleEndian.PutUint32(buf[24:], speechMixRate)
	binary.LittleEndian.PutUint32(buf[28:], speechMixRate*channels*wavBits/8) //nolint:mnd // bytes per second
	binary.LittleEndian.PutUint16(buf[32:], channels*wavBits/8)               //nolint:mnd // bytes per frame
	binary.LittleEndian.PutUint16(buf[34:], wavBits)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataBytes)) //nolint:gosec // bounded by the length of one spoken element

	for _, s := range samples {
		buf = binary.LittleEndian.AppendUint16(buf, pcmWord(s))
	}

	return buf
}

// speechParseWAV reads a 16-bit PCM WAV into mono. An engine that streams its
// output may write a data length that is too big or zero; the data is then
// whatever follows the header.
func speechParseWAV(b []byte) (speechPCM, error) {
	if len(b) < wavHeaderBytes || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return speechPCM{}, errors.New("the speech engine did not return a WAV file")
	}

	var (
		channels, bits int
		rate           int
	)

	for pos := 12; pos+8 <= len(b); {
		id, size := string(b[pos:pos+4]), int(binary.LittleEndian.Uint32(b[pos+4:]))
		body := pos + wavChunkHeader

		switch id {
		case "fmt ":
			if body+wavFmtChunkBytes > len(b) {
				return speechPCM{}, errors.New("truncated WAV format chunk")
			}

			if f := binary.LittleEndian.Uint16(b[body:]); f != wavPCM {
				return speechPCM{}, fmt.Errorf("the speech engine returned WAV format %d, want 16-bit PCM", f)
			}

			channels = int(binary.LittleEndian.Uint16(b[body+2:]))
			rate = int(binary.LittleEndian.Uint32(b[body+4:]))
			bits = int(binary.LittleEndian.Uint16(b[body+14:]))
		case "data":
			if bits != wavBits || channels < 1 || rate <= 0 {
				return speechPCM{}, fmt.Errorf("unsupported WAV: %d channels, %d bits, %d Hz", channels, bits, rate)
			}

			end := body + size
			if size == 0 || end > len(b) || end < body {
				end = len(b)
			}

			return speechMono(b[body:end], channels, rate), nil
		}

		if size < 0 || body+size > len(b) {
			break
		}

		pos = body + size + size%wavChunkPad
	}

	return speechPCM{}, errors.New("the WAV file has no audio")
}

// speechMono averages the channels of 16-bit little-endian frames.
func speechMono(data []byte, channels, rate int) speechPCM {
	frame := channels * 2 //nolint:mnd // two bytes per 16-bit sample
	out := make([]int16, 0, len(data)/frame)

	for i := 0; i+frame <= len(data); i += frame {
		sum := 0

		for c := 0; c < channels; c++ {
			sum += int(int16(binary.LittleEndian.Uint16(data[i+c*2:]))) //nolint:gosec // reinterpreting the sample bits as signed is the WAV format
		}

		out = append(out, int16(min(max(sum/channels, math.MinInt16), math.MaxInt16)))
	}

	return speechPCM{Rate: rate, Samples: out}
}

// pcmWord is the 16 bits of sample s as a WAV file stores them.
func pcmWord(s int16) uint16 { return uint16(int32(s) & math.MaxUint16) }

const (
	speechChannels = 2 // the mix is interleaved stereo
	wavChunkHeader = 8 // a RIFF chunk starts with its id and size, 4 bytes each
	wavChunkPad    = 2 // RIFF chunks are padded to an even length
)
