//go:build linux && !android

package clipboard

import "encoding/binary"

func pickAuth(b []byte, host, num string) (string, []byte) {
	var name string
	var data []byte
	best := 0

	for len(b) > 0 {
		fam, addr, disp, nm, dat, rest, ok := nextAuth(b)
		if !ok {
			break
		}

		b = rest
		if disp != "" && disp != num {
			continue
		}

		if nm != "" && nm != "MIT-MAGIC-COOKIE-1" {
			continue
		}

		score := 1
		if fam == 256 && addr == host {
			score = 3
		} else if fam == 65535 || fam == 252 {
			score = 2
		}

		if score > best {
			best = score
			name = nm
			data = dat
		}
	}

	return name, data
}

func nextAuth(b []byte) (uint16, string, string, string, []byte, []byte, bool) {
	if len(b) < xAuthHdr {
		return 0, "", "", "", nil, nil, false
	}

	fam := binary.BigEndian.Uint16(b)
	addr, b, ok := cutStr(b[2:])
	if !ok {
		return 0, "", "", "", nil, nil, false
	}

	disp, b, ok := cutStr(b)
	if !ok {
		return 0, "", "", "", nil, nil, false
	}

	name, b, ok := cutStr(b)
	if !ok {
		return 0, "", "", "", nil, nil, false
	}

	raw, b, ok := cutStr(b)
	if !ok {
		return 0, "", "", "", nil, nil, false
	}

	return fam, addr, disp, name, []byte(raw), b, true
}

func cutStr(b []byte) (string, []byte, bool) {
	if len(b) < xAuthLen {
		return "", nil, false
	}

	n := int(binary.BigEndian.Uint16(b))
	b = b[2:]

	if n < 0 || len(b) < n {
		return "", nil, false
	}

	return string(b[:n]), b[n:], true
}
