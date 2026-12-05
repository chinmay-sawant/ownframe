package main

import "fmt"

// bsc is one block-step example. A sample is lines*16px of text with 4px padding
// and a 1px border, so it is 16*lines+10px tall, with margins of 6px unless a
// case says otherwise.
func bsc(id, title, style string, lines int, kv ...any) exCase {
	return exCase{ID: id, Title: title, Style: style, Num: exN(append([]any{"lines", lines}, kv...)...)}
}

// bsCases are the five rows of the block-step family, by property.
//
//nolint:funlen // one table of examples
func bsCases() map[string][]exCase {
	rows := map[string][]exCase{}

	// block-step-size: the step itself, with the other longhands at their initial values.
	size := []exCase{
		bsc("bs-size-0", "control: no block-step-size", "", 3),
		bsc("bs-size-1", "block-step-size:12px  (outer 70px)", "block-step-size:12px", 3),
		bsc("bs-size-2", "block-step-size:16px", "block-step-size:16px", 3),
		bsc("bs-size-3", "block-step-size:20px", "block-step-size:20px", 3),
		bsc("bs-size-4", "block-step-size:24px", "block-step-size:24px", 3),
		bsc("bs-size-5", "block-step-size:30px", "block-step-size:30px", 3),
		bsc("bs-size-6", "block-step-size:32px", "block-step-size:32px", 3),
		bsc("bs-size-7", "block-step-size:40px, two lines", "block-step-size:40px", 2),
		bsc("bs-size-8", "block-step-size:48px", "block-step-size:48px", 3),
		bsc("bs-size-9", "block-step-size:50px, four lines", "block-step-size:50px", 4),
		bsc("bs-size-10", "block-step-size:100px  (one step is taller than the box)", "block-step-size:100px", 3),
		bsc("bs-size-11", "block-step-size:24px, five lines", "block-step-size:24px", 5),
		bsc("bs-size-12", "block-step-size:0px  (not a step)", "block-step-size:0px", 3),
		bsc("bs-size-13", "block-step-size:-8px  (negative is invalid: dropped)", "block-step-size:-8px", 3),
	}
	rows["block-step-size"] = size

	// block-step-insert: where the extra space goes, with a 32px step and the three align values.
	ins := make([]exCase, 0, 12)

	for _, in := range []string{"margin-box", "padding-box", "content-box"} {
		for _, al := range []string{"center", "start", "end"} {
			id := fmt.Sprintf("bs-ins-%d", len(ins))
			ins = append(ins, bsc(id, fmt.Sprintf("32px %s %s", in, al), fmt.Sprintf("block-step-size:32px;block-step-insert:%s;block-step-align:%s", in, al), 3))
		}
	}

	ins = append(ins,
		bsc("bs-ins-9", "32px, insert left at its initial value (margin-box)", "block-step-size:32px", 3),
		bsc("bs-ins-10", "32px padding-box, round down: the padding shrinks", "block-step-size:32px;block-step-insert:padding-box;block-step-round:down", 3),
		bsc("bs-ins-11", "32px content-box, round down: the content shrinks", "block-step-size:32px;block-step-insert:content-box;block-step-round:down", 3),
		bsc("bs-ins-12", "32px margin-box, round down: the margins shrink", "block-step-size:32px;block-step-insert:margin-box;block-step-round:down", 3),
	)
	rows["block-step-insert"] = ins

	// block-step-align: before, after or both, for each insert.
	al := make([]exCase, 0, 12)

	for _, in := range []string{"margin-box", "padding-box", "content-box"} {
		for _, a := range []string{"auto", "center", "start", "end"} {
			id := fmt.Sprintf("bs-al-%d", len(al))
			al = append(al, bsc(id, fmt.Sprintf("32px %s block-step-align:%s", in, a), fmt.Sprintf("block-step-size:32px;block-step-insert:%s;block-step-align:%s", in, a), 2))
		}
	}

	rows["block-step-align"] = al

	// block-step-round: up, down and nearest on boxes that land at different places between two steps.
	rnd := []exCase{}

	for _, c := range []struct {
		tag   string
		lines int
		mar   float64
	}{
		{"outer 38px, closer to 48px than 24px", 1, 6},
		{"outer 70px, closer to 72px than 48px", 3, 6},
		{"outer 60px, exactly half way: nearest goes up", 2, 9},
		{"outer 72px, already a multiple", 2, 15},
	} {
		for _, mode := range []string{"up", "down", "nearest"} {
			id := fmt.Sprintf("bs-rd-%d", len(rnd))
			rnd = append(rnd, bsc(id, fmt.Sprintf("24px %s, %s", mode, c.tag), "block-step-size:24px;block-step-round:"+mode, c.lines, "mt", c.mar, "mb", c.mar))
		}
	}

	rows["block-step-round"] = rnd

	// block-step: the shorthand in every shape, to see the four longhands the engine makes of it.
	sh := []exCase{
		bsc("bs-sh-0", "block-step:32px  (the other three are initial)", "block-step:32px", 3),
		bsc("bs-sh-1", "block-step:32px padding-box", "block-step:32px padding-box", 3),
		bsc("bs-sh-2", "block-step:padding-box 32px  (order does not matter)", "block-step:padding-box 32px", 3),
		bsc("bs-sh-3", "block-step:32px end", "block-step:32px end", 3),
		bsc("bs-sh-4", "block-step:32px nearest", "block-step:32px nearest", 3),
		bsc("bs-sh-5", "block-step:32px margin-box center nearest", "block-step:32px margin-box center nearest", 3),
		bsc("bs-sh-6", "block-step:32px content-box start down", "block-step:32px content-box start down", 3),
		bsc("bs-sh-7", "block-step:center 20px", "block-step:center 20px", 3),
		bsc("bs-sh-8", "block-step:start 40px nearest padding-box", "block-step:start 40px nearest padding-box", 3),
		bsc("bs-sh-9", "block-step:none", "block-step:none", 3),
		bsc("bs-sh-10", "block-step:down  (no size, so no step)", "block-step:down", 3),
		bsc("bs-sh-11", "block-step:24px 24px  (two sizes: invalid, dropped)", "block-step:24px 24px", 3),
		bsc("bs-sh-12", "block-step:24px up up  (a value twice: invalid, dropped)", "block-step:24px up up", 3),
	}
	rows["block-step"] = sh

	return rows
}
