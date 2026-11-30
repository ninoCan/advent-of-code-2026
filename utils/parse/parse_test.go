package parse

import (
	"slices"
	"testing"
)

func TestInts(t *testing.T) {
	if got := Ints("p=3,-4 v=10"); !slices.Equal(got, []int{3, -4, 10}) {
		t.Errorf("Ints = %v", got)
	}
}

func TestBlocks(t *testing.T) {
	got := Blocks([]string{"a", "b", "", "c", ""})
	if len(got) != 2 || len(got[0]) != 2 || got[1][0] != "c" {
		t.Errorf("Blocks = %v", got)
	}
}
