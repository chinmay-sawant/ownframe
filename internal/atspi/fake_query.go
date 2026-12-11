package atspi

import "slices"

// Claimed returns well-known names this recorder accepted.
func (b *FakeBus) Claimed() []string {
	return slices.Clone(b.claimed)
}

// Apps returns published trees in order.
func (b *FakeBus) Apps() []Application {
	return slices.Clone(b.apps)
}

// Events returns notifications with no accessible text payload.
func (b *FakeBus) Events() []Event {
	return slices.Clone(b.events)
}
