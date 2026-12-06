package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/chinmay-sawant/ownframe"
)

// App holds the catalog and the tabs. It builds one page per tab.
type App struct {
	cat        *Catalog
	tabs       []Tab
	scrollDemo *scrollDemoState
	// speech plays the Speech and aural tab through the machine's own voice.
	speech *speechSession
	// audio plays the Audio player tab through the Ebiten audio context.
	audio *audioSession
	// video plays the Video player tab: a bundled clip decoded in pure Go.
	video *videoSession
}

// NewApp loads the catalog at path and the tabs.
func NewApp(catalog string) (*App, error) {
	cat, err := LoadCatalog(catalog)
	if err != nil {
		return nil, err
	}

	st := defaultScrollDemoState()
	sp := newSpeechSession(speechRealEnv())
	a := &App{cat: cat, tabs: allTabsWith(st, sp), scrollDemo: st, speech: sp, audio: newAudioSession(audioRealEnv()), video: newVideoSession(videoRealEnv())}
	a.bindAudio()
	a.bindVideo()

	for _, t := range a.tabs {
		for _, n := range t.Names() {
			if _, ok := cat.Status(n); !ok {
				return nil, fmt.Errorf("tab %s names %q, which is not in the catalog", t.ID, n)
			}
		}
	}

	return a, nil
}

// FirstTab is the tab open at start.
func (a *App) FirstTab() string { return a.tabs[0].ID }

// pageTick is the page tick of the window and of -web: every tab that moves
// with time follows its own state here.
func (a *App) pageTick(page *ownframe.Page) func(context.Context) error {
	ticks := []func(context.Context) error{a.speechTick(page), a.audioTick(page), a.videoTick(page)}

	return func(ctx context.Context) error {
		var errs []error

		for _, tick := range ticks {
			errs = append(errs, tick(ctx))
		}

		return errors.Join(errs...)
	}
}
