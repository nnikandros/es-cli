package test

import (
	"reflect"
	"testing"

	"escobra/cmd"

	"github.com/spf13/cobra"
)

func TestParseArgsIntoString(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"many indices", []string{"first-index", "second-index", "third-*"}, "first-index,second-index,third-*"},
		{"one index", []string{"first-index"}, "first-index"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cmd.ParseArgsIntoString(&cobra.Command{}, tt.args); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReverse(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		tests := []struct{ in, want []int }{
			{[]int{}, []int{}},
			{[]int{1}, []int{1}},
			{[]int{1, 2}, []int{2, 1}},
			{[]int{1, 2, 3}, []int{3, 2, 1}},
		}
		for _, tt := range tests {
			if got := cmd.Reverse(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		}
	})

	t.Run("strings", func(t *testing.T) {
		if got := cmd.Reverse([]string{"a", "b", "c"}); !reflect.DeepEqual(got, []string{"c", "b", "a"}) {
			t.Errorf("got %v", got)
		}
	})

	t.Run("mutates input in place", func(t *testing.T) {
		in := []int{1, 2, 3}
		cmd.Reverse(in)
		if !reflect.DeepEqual(in, []int{3, 2, 1}) {
			t.Errorf("input = %v", in)
		}
	})
}
