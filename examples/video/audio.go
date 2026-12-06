package video

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/gen2brain/mpeg"

	"github.com/chinmay-sawant/ownframe/examples/music"
)

// PCM is the whole sound of a clip, decoded: 16-bit little-endian samples,
// the channels interleaved. A clip a few seconds long is a few megabytes, which
// makes a seek a matter of a byte offset.
type PCM struct {
	Rate     int
	Channels int
	Data     []byte
}

// bytesPerSample is the width of one 16-bit sample.
const bytesPerSample = 2

// Duration is how long the sound lasts.
func (p *PCM) Duration() time.Duration {
	if p == nil || p.Rate <= 0 || p.Channels <= 0 {
		return 0
	}

	frames := len(p.Data) / (bytesPerSample * p.Channels)

	return time.Duration(float64(frames) / float64(p.Rate) * float64(time.Second))
}

// DecodeAudio decodes the MP2 stream of data into PCM.
func DecodeAudio(data []byte) (*PCM, error) {
	m, err := mpeg.New(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("video: open: %w", err)
	}

	m.SetVideoEnabled(false)

	if !m.HasHeaders() || m.NumAudioStreams() == 0 {
		return nil, ErrNoAudio
	}

	pcm := &PCM{Rate: m.Samplerate(), Channels: m.Channels()}
	if pcm.Rate <= 0 || pcm.Channels <= 0 {
		return nil, ErrNoAudio
	}

	for {
		s := m.DecodeAudio()
		if s == nil {
			break
		}

		for _, v := range s.Interleaved {
			pcm.Data = binary.LittleEndian.AppendUint16(pcm.Data, uint16(int32(toInt16(v))&math.MaxUint16))
		}
	}

	if len(pcm.Data) == 0 {
		return nil, ErrNoAudio
	}

	return pcm, nil
}

// toInt16 scales a float sample in -1..1 to a 16-bit one.
func toInt16(v float32) int16 {
	const full = 32767

	switch {
	case v >= 1:
		return full
	case v <= -1:
		return -full
	}

	return int16(math.Round(float64(v) * full))
}

// WAV wraps the PCM in a canonical RIFF/WAVE header, the form music.NewSound
// takes.
func (p *PCM) WAV() []byte {
	const (
		headerLen = 44
		fmtLen    = 16
		formatPCM = 1
		bits      = 16
	)

	out := make([]byte, headerLen, headerLen+len(p.Data))
	blockAlign := p.Channels * bytesPerSample

	copy(out, "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(headerLen-8+len(p.Data))) //nolint:gosec // reason: a clip is a few megabytes, far below 4 GiB.
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], fmtLen)
	binary.LittleEndian.PutUint16(out[20:], formatPCM)
	binary.LittleEndian.PutUint16(out[22:], uint16(p.Channels))        //nolint:gosec // reason: 1 or 2 channels.
	binary.LittleEndian.PutUint32(out[24:], uint32(p.Rate))            //nolint:gosec // reason: a sample rate of a few tens of thousands.
	binary.LittleEndian.PutUint32(out[28:], uint32(p.Rate*blockAlign)) //nolint:gosec // reason: same bound.
	binary.LittleEndian.PutUint16(out[32:], uint16(blockAlign))        //nolint:gosec // reason: 2 or 4.
	binary.LittleEndian.PutUint16(out[34:], bits)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(len(p.Data))) //nolint:gosec // reason: bounded as above.

	return append(out, p.Data...)
}

// OpenVoice turns decoded sound into a voice. The default plays it through
// the Ebiten audio context the window created; it reports music.ErrNoAudio
// when there is none, which is the case in tests and when the window was
// started without a sound device.
type OpenVoice func(pcm *PCM) (music.Voice, error)

// EbitenVoice plays pcm through the running Ebiten audio context.
func EbitenVoice(pcm *PCM) (music.Voice, error) {
	sound, err := music.NewSound(pcm.WAV())
	if sound == nil {
		return nil, err
	}

	return sound, err
}
