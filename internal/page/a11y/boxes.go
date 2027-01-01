package a11y

import "github.com/chinmay-sawant/blinkless/layout"

// UniqueBoxes indexes boxes by id and counts duplicates.
func UniqueBoxes(boxes []layout.Box) (map[string]*layout.Box, map[string]int) {
	byID, counts := make(map[string]*layout.Box, len(boxes)), make(map[string]int, len(boxes))
	for i := range boxes {
		box := &boxes[i]
		if box.ID != "" {
			byID[box.ID] = box
			counts[box.ID]++
		}
	}
	return byID, counts
}
