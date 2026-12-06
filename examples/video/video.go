// Package video plays a short MPEG-1 clip: it decodes the picture and the MP2
// sound in pure Go (github.com/gen2brain/mpeg), keeps the picture in step with
// the sound, and hands the page one RGBA frame at a time. The decoder keeps the
// whole clip in memory (4:2:0, about 90 KB a picture), so a seek costs nothing
// and always lands on the exact picture; that suits a clip of seconds, not a
// film. It is example-side
// support, like examples/music: the Video player tab of blinkless-all shows the
// frames, and package ownframe itself does not import it. The library has no
// video element; a page shows the frames as an image it patches.
package video

import (
	"bytes"
	_ "embed" // the clip is part of the example binary
	"errors"
	"fmt"
	"image"
	"image/draw"
	"sync"
	"time"

	"github.com/gen2brain/mpeg"
)

// Clip is one playable video with the credit its licence asks for.
type Clip struct {
	Title   string
	Creator string
	License string
	URL     string
	// Note says in one line how the bundled file was made from the original.
	Note string
	// Data is an MPEG program stream: MPEG-1 video and MP2 audio.
	Data []byte
}

//go:embed assets/bbb.mpg
var bigBuckBunny []byte //nolint:gochecknoglobals // reason: embedded read-only asset.

// BigBuckBunny is the bundled clip: 16 seconds of the open movie "Big Buck
// Bunny" by the Blender Foundation (CC BY 3.0), scaled to 320x180 and encoded
// as MPEG-1 video with MP2 sound. assets/ATTRIBUTION says the same in a file.
func BigBuckBunny() Clip {
	return Clip{
		Title:   "Big Buck Bunny",
		Creator: "Blender Foundation (Peach open movie project)",
		License: "Creative Commons Attribution 3.0 (CC BY 3.0)",
		URL:     "https://peach.blender.org/",
		Note:    "Seconds 22 to 38 of the 320x180 release, re-encoded as MPEG-1 video and MP2 audio.",
		Data:    bigBuckBunny,
	}
}

// Frame is one picture. Image is the caller's: nothing writes to it again.
type Frame struct {
	// Index counts from 0 at the first picture.
	Index int
	// Time is when the picture is due, Index over the frame rate.
	Time  time.Duration
	Image *image.RGBA
}

// Errors the decoders report.
var (
	ErrNoVideo = errors.New("video: the clip has no MPEG-1 video stream")
	ErrNoAudio = errors.New("video: the clip has no MP2 audio stream")
)

// Video is every picture of a clip.
type Video struct {
	w, h   int
	fps    float64
	frames []*image.YCbCr
}

// DecodeVideo decodes the picture stream of data.
func DecodeVideo(data []byte) (*Video, error) {
	m, err := mpeg.New(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("video: open: %w", err)
	}

	m.SetAudioEnabled(false)

	if !m.HasHeaders() || m.NumVideoStreams() == 0 {
		return nil, ErrNoVideo
	}

	v := &Video{w: m.Width(), h: m.Height(), fps: m.Framerate()}
	if v.w <= 0 || v.h <= 0 || v.fps <= 0 {
		return nil, ErrNoVideo
	}

	for {
		f := m.DecodeVideo()
		if f == nil {
			break
		}

		v.frames = append(v.frames, cloneYCbCr(f.YCbCr()))
	}

	if len(v.frames) == 0 {
		return nil, ErrNoVideo
	}

	return v, nil
}

// cloneYCbCr copies a picture out of the decoder's reused buffers.
func cloneYCbCr(src *image.YCbCr) *image.YCbCr {
	dst := *src
	dst.Y = append([]byte(nil), src.Y...)
	dst.Cb = append([]byte(nil), src.Cb...)
	dst.Cr = append([]byte(nil), src.Cr...)

	return &dst
}

// Size is the picture size in pixels.
func (v *Video) Size() (width, height int) { return v.w, v.h }

// FPS is the frame rate.
func (v *Video) FPS() float64 { return v.fps }

// Len is the number of pictures.
func (v *Video) Len() int { return len(v.frames) }

// Duration is the length of the clip: Len over the frame rate.
func (v *Video) Duration() time.Duration { return v.TimeOf(len(v.frames)) }

// TimeOf is when picture index is due.
func (v *Video) TimeOf(index int) time.Duration {
	return time.Duration(float64(index) / v.fps * float64(time.Second))
}

// IndexAt is the picture on screen at time t, clamped to the clip.
func (v *Video) IndexAt(t time.Duration) int {
	if t <= 0 {
		return 0
	}

	i := int(t.Seconds()*v.fps + 1e-9) //nolint:mnd // reason: tolerance for a time a rounding error below a frame boundary.

	return min(i, len(v.frames)-1)
}

// Frame converts picture index, clamped to the clip, to RGBA.
func (v *Video) Frame(index int) Frame {
	index = min(max(index, 0), len(v.frames)-1)

	src := v.frames[index]
	img := image.NewRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)

	return Frame{Index: index, Time: v.TimeOf(index), Image: img}
}

// Media is a clip decoded once: every picture and the whole sound. It is
// read-only, so Players and tests share it.
type Media struct {
	Clip  Clip
	Video *Video
	// PCM is nil when the clip has no usable sound track.
	PCM *PCM
}

// Decode decodes the pictures and the sound of clip. A clip with no sound is
// fine; one with no pictures is not.
func Decode(clip Clip) (*Media, error) {
	vid, err := DecodeVideo(clip.Data)
	if err != nil {
		return nil, err
	}

	m := &Media{Clip: clip, Video: vid}
	if pcm, audioErr := DecodeAudio(clip.Data); audioErr == nil {
		m.PCM = pcm
	}

	return m, nil
}

//nolint:gochecknoglobals // reason: one shared decode of the bundled clip.
var (
	bundledOnce  sync.Once
	bundledMedia *Media
	bundledErr   error
)

// Bundled decodes BigBuckBunny the first time it is called and returns the
// same Media afterwards.
func Bundled() (*Media, error) {
	bundledOnce.Do(func() { bundledMedia, bundledErr = Decode(BigBuckBunny()) })

	return bundledMedia, bundledErr
}
