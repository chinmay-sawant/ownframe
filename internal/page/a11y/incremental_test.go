package a11y

import (
	"reflect"
	"testing"

	"github.com/chinmay-sawant/blinkless/layout"
)

func TestSnapshotMatchesRebuild(t *testing.T) {
	var s State
	s.Commit(`<label for="q"><span id="name">Label</span></label><input id="q"><p id="help">Hint</p><button id="b" aria-describedby="help" aria-labelledby="name">ok</button><div id="other">original</div><p>anonymous</p>`)
	v := View{Boxes: []layout.Box{{ID: "q", W: 40}, {Tag: "p", Text: "anonymous", W: 25}}, Controls: map[string]Control{"q": {ID: "q", Editable: true, Tag: "input", Value: "draft"}}}
	check := func() {
		t.Helper()
		v.Revision++
		got, err := Tree(&s, v)
		if err != nil {
			t.Fatal(err)
		}
		v.Document = s.document
		want := build(s.root, v, s.index(), 0)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("revision %d got %+v want %+v", v.Revision, got, want)
		}
		got.Nodes[0].Children[0] = "tampered"
		for i := range got.Nodes {
			if len(got.Nodes[i].Actions) > 0 {
				got.Nodes[i].Actions[0] = 99
			}
		}
	}
	check()
	v.Focused = "q"
	v.Title = "new"
	v.Boxes[0].W = 75
	v.Boxes[1].W = 50
	check()
	v.Controls["q"] = Control{ID: "q", Type: "password", Value: "private", Disabled: true}
	v.Boxes = append(v.Boxes, layout.Box{ID: "q"})
	check()
	for _, slot := range s.snapshot.roles {
		if slot.control.Type == "password" && slot.control.Value != "" {
			t.Fatal("password retained in snapshot")
		}
	}
	delete(v.Controls, "q")
	for _, pair := range [][2]string{{"name", "Changed"}, {"help", "Details"}, {"other", "new"}, {"other", " "}, {"other", "again"}} {
		s.Apply(pair[0], []Edit{{Text: &pair[1]}})
		check()
	}
	s.Apply("b", []Edit{{Attribute: "disabled", Value: ""}})
	check()
	s.Apply("b", []Edit{{Attribute: "aria-hidden", Value: "true"}})
	check()
	s.Apply("b", []Edit{{RemoveAttribute: "aria-hidden"}})
	check()
	s.Apply("other", []Edit{{AppendHTML: `<button id="appended">new</button>`}})
	check()
	s.Apply("appended", []Edit{{Remove: true}})
	check()
}

func TestRetainSnapshotForDataUpdate(t *testing.T) {
	var s State
	const start = `<p id="a">first</p><p id="other">unchanged</p>`
	const next = `<p id="a">second</p><p id="other">unchanged</p>`
	s.Commit(start)
	before, err := Tree(&s, View{})
	if err != nil {
		t.Fatal(err)
	}
	cache := s.snapshot
	value := "second"
	if !s.CommitText(start, next, []Edit{{ID: "a", Text: &value}}) {
		t.Fatal("refused leaf update")
	}
	after, err := Tree(&s, View{Revision: 2})
	if err != nil {
		t.Fatal(err)
	}
	if cache != s.snapshot || before.Nodes[1].Name != "first" || after.Nodes[1].Name != "second" || s.Source() != next {
		t.Fatal("lost snapshot or stale text")
	}
	s.Apply("a", []Edit{{Text: &value}})
	if s.CommitText(next, start, []Edit{{ID: "a", Text: &value}}) {
		t.Fatal("accepted divergent source")
	}
}
