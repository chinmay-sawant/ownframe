package clipboard

import "testing"

func TestClearEmptiesMemory(t *testing.T) {
	UseMemory(true)
	if err := Write("secret"); err != nil {
		t.Fatal(err)
	}
	Clear()

	if got, err := Read(); err != nil || got != "" {
		t.Fatalf("Read() = %q, %v", got, err)
	}
}
