//go:build linux && !android

package clipboard

import (
	"errors"
	"net"
	"os"
	"testing"
)

func TestRoundAfterFail(t *testing.T) {
	a, b := net.Pipe()
	defer func() { _ = b.Close() }()

	x := &xClient{c: a, dead: make(chan struct{}), wait: map[uint16]chan xReply{}}
	x.fail()

	if _, err := x.round([]byte{0}); !errors.Is(err, ErrX11) {
		t.Fatalf("round after fail = %v, want ErrX11", err)
	}
}

func TestWLReaderStrRejectsHugeLength(t *testing.T) {
	r := &wlReader{b: []byte{0, 0, 0, 0x80, 'a', 0, 0, 0}}
	if s := r.str(); s != "" || r.err == nil {
		t.Fatalf("str = %q err %v, want protocol error", s, r.err)
	}
}

func TestWLConnCloseClosesQueuedFDs(t *testing.T) {
	uc1, uc2 := unixPair(t)
	defer func() { _ = uc2.Close() }()

	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pw.Close() }()

	w := &wlConn{c: uc1, fds: []*os.File{pr}}
	w.close()

	if _, err := pr.Stat(); err == nil {
		t.Fatal("queued fd still open after close")
	}

	if w.popFD() != nil {
		t.Fatal("fds not drained")
	}
}

func TestWLOffersBounded(t *testing.T) {
	s := &wlSession{offers: map[uint32][]string{}}

	for i := range uint32(wlMaxOffers * 3) {
		r := &wlReader{b: []byte{byte(i), byte(i >> 8), 0, 0}}
		s.deviceEvent(wlEvDataOffr, r)
	}

	if len(s.offers) > wlMaxOffers {
		t.Fatalf("offers = %d, want <= %d", len(s.offers), wlMaxOffers)
	}
}

func unixPair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	t.Helper()

	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: t.TempDir() + "/s", Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	ua, ok := ln.Addr().(*net.UnixAddr)
	if !ok {
		t.Fatalf("unexpected addr type %T", ln.Addr())
	}
	c1, err := net.DialUnix("unix", nil, ua)
	if err != nil {
		t.Fatal(err)
	}

	c2, err := ln.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}

	return c1, c2
}
