package video

import (
	"bytes"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

func TestBundledClipHasThePromisedShape(t *testing.T) {
	c := BigBuckBunny()
	if c.Title != "Big Buck Bunny" || c.Creator == "" || c.License == "" || c.URL == "" {
		t.Fatalf("the clip must carry its credit, got %+v", c)
	}

	if size := len(c.Data); size == 0 || size > 2<<20 {
		t.Fatalf("clip is %d bytes, want 1 byte to 2 MiB", size)
	}

	v, err := DecodeVideo(c.Data)
	if err != nil {
		t.Fatal(err)
	}

	if w, h := v.Size(); w != 320 || h != 180 {
		t.Fatalf("size %dx%d, want 320x180", w, h)
	}

	if v.FPS() != 24 || v.Len() != 384 || v.Duration() != 16*time.Second {
		t.Fatalf("fps %v frames %d duration %v, want 24, 384, 16s", v.FPS(), v.Len(), v.Duration())
	}
}

func TestFramesAreFullPicturesThatChangeOverTime(t *testing.T) {
	m, err := Bundled()
	if err != nil {
		t.Fatal(err)
	}

	v := m.Video

	first, mid, last := v.Frame(0), v.Frame(v.Len()/2), v.Frame(v.Len()-1)

	for _, f := range []Frame{first, mid, last} {
		if b := f.Image.Bounds(); b.Dx() != 320 || b.Dy() != 180 {
			t.Fatalf("frame %d bounds %v", f.Index, b)
		}

		if colours(f.Image.Pix) < 200 {
			t.Fatalf("frame %d has %d distinct colours: it is not a picture", f.Index, colours(f.Image.Pix))
		}

		if f.Image.Pix[3] != 0xff {
			t.Fatalf("frame %d is not opaque", f.Index)
		}
	}

	if bytes.Equal(first.Image.Pix, mid.Image.Pix) || bytes.Equal(mid.Image.Pix, last.Image.Pix) || bytes.Equal(first.Image.Pix, last.Image.Pix) {
		t.Fatal("first, middle and last frames are not all different")
	}

	if first.Index != 0 || mid.Index != 192 || last.Index != 383 || last.Time != v.TimeOf(383) {
		t.Fatalf("frame labels %d %d %d at %v", first.Index, mid.Index, last.Index, last.Time)
	}

	// Neighbours differ a little, a second apart a lot: the picture moves.
	near, far := changed(v.Frame(100), v.Frame(101)), changed(v.Frame(100), v.Frame(124))
	if near == 0 || far <= near {
		t.Fatalf("pixels changed between frames 100 and 101: %d, between 100 and 124: %d", near, far)
	}
}

func TestFrameDoesNotAliasTheStore(t *testing.T) {
	m, err := Bundled()
	if err != nil {
		t.Fatal(err)
	}

	v := m.Video

	f := v.Frame(50)
	for i := range f.Image.Pix {
		f.Image.Pix[i] = 0
	}

	if g := v.Frame(50); colours(g.Image.Pix) < 200 {
		t.Fatal("scribbling on a frame changed the store")
	}
}

// colours counts the distinct RGBA values in pix.
func colours(pix []byte) int {
	seen := map[[4]byte]bool{}
	for i := 0; i+3 < len(pix); i += 4 {
		seen[[4]byte{pix[i], pix[i+1], pix[i+2], pix[i+3]}] = true
	}

	return len(seen)
}

// changed counts the bytes that differ between two frames.
func changed(a, b Frame) int {
	n := 0

	for i := range a.Image.Pix {
		if a.Image.Pix[i] != b.Image.Pix[i] {
			n++
		}
	}

	return n
}

func TestIndexAtRoundsDownToTheFrameOnScreen(t *testing.T) {
	m, err := Bundled()
	if err != nil {
		t.Fatal(err)
	}

	v := m.Video

	for _, c := range []struct {
		t    time.Duration
		want int
	}{
		{0, 0}, {41 * time.Millisecond, 0}, {42 * time.Millisecond, 1},
		{time.Second, 24}, {16 * time.Second, 383}, {20 * time.Second, 383}, {-1, 0},
	} {
		if got := v.IndexAt(c.t); got != c.want {
			t.Errorf("IndexAt(%v) = %d, want %d", c.t, got, c.want)
		}
	}
}

func TestAudioDecodesToTheClipLength(t *testing.T) {
	pcm, err := DecodeAudio(BigBuckBunny().Data)
	if err != nil {
		t.Fatal(err)
	}

	if pcm.Rate != 48000 || pcm.Channels != 2 {
		t.Fatalf("sound is %d Hz in %d channels, want 48000 in 2", pcm.Rate, pcm.Channels)
	}

	if d := pcm.Duration(); d < 15900*time.Millisecond || d > 16100*time.Millisecond {
		t.Fatalf("sound lasts %v, want about 16s", d)
	}

	var loud int
	for i := 0; i+1 < len(pcm.Data); i += 2 {
		if s := int16(pcm.Data[i]) | int16(pcm.Data[i+1])<<8; s > 1000 || s < -1000 {
			loud++
		}
	}

	if loud < 1000 {
		t.Fatalf("only %d loud samples: the sound track is silent", loud)
	}
}

func TestPCMWrapsAsAWAVEthatDecodesBack(t *testing.T) {
	pcm, err := DecodeAudio(BigBuckBunny().Data)
	if err != nil {
		t.Fatal(err)
	}

	s, err := wav.DecodeWithoutResampling(bytes.NewReader(pcm.WAV()))
	if err != nil {
		t.Fatal(err)
	}

	if s.Length() != int64(len(pcm.Data)) || s.SampleRate() != pcm.Rate {
		t.Fatalf("WAV length %d rate %d, want %d and %d", s.Length(), s.SampleRate(), len(pcm.Data), pcm.Rate)
	}
}

func TestNotAnMPEGStreamIsRefused(t *testing.T) {
	if _, err := DecodeVideo([]byte("this is not a video file at all, only text")); err == nil {
		t.Fatal("garbage opened as a video")
	}

	if _, err := DecodeAudio(nil); err == nil {
		t.Fatal("nothing opened as a sound")
	}
}
