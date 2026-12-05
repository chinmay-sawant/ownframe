package main

import "fmt"

// App holds the catalog and the tabs. It builds one page per tab.
type App struct {
	cat        *Catalog
	tabs       []Tab
	scrollDemo *scrollDemoState
	// speech plays the Speech and aural tab through the machine's own voice.
	speech *speechSession
}

// NewApp loads the catalog at path and the tabs.
func NewApp(catalog string) (*App, error) {
	cat, err := LoadCatalog(catalog)
	if err != nil {
		return nil, err
	}

	st := defaultScrollDemoState()
	sp := newSpeechSession(speechRealEnv())
	a := &App{cat: cat, tabs: allTabsWith(st, sp), scrollDemo: st, speech: sp}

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
