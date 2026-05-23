package practice

import (
	"reflect"
	"sort"
	"testing"
)

func TestGroupBy(t *testing.T) {
	items := []string{"apple", "avocado", "banana", "blueberry", "cherry"}
	byFirst := func(s string) string { return string(s[0]) }

	got := GroupBy(items, byFirst)

	for _, v := range got {
		sort.Strings(v)
	}

	want := map[string][]string{
		"a": {"apple", "avocado"},
		"b": {"banana", "blueberry"},
		"c": {"cherry"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GroupBy() = %v, want %v", got, want)
	}
}
