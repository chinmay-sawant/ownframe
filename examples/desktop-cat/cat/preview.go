package cat

import (
	"context"

	"github.com/chinmay-sawant/ownframe"
)

// ServePreview applies inbox notifications before serializing each web frame.
// PollFunc runs under the web server's request lock, so page updates never
// race with a click or a frame read.
func (c *Companion) ServePreview(ctx context.Context, addr string) error {
	return ownframe.ServeWithOptions(ctx, c.Page, addr, ownframe.ServeOptions{PollFunc: c.pollInbox})
}

func (c *Companion) pollInbox(ctx context.Context) error {
	if !c.receive() {
		return nil
	}

	return c.Page.Redraw(ctx)
}
