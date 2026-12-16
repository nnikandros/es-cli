package test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"escobra/cmd"

	"github.com/spf13/cobra"
)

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

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestReadIndicesFromStdin(t *testing.T) {
	t.Run("reads one name per line, skipping blanks", func(t *testing.T) {
		c := &cobra.Command{}
		c.SetIn(strings.NewReader("idx-1\n\n  idx-2  \nidx-3\n"))
		got, err := cmd.ReadIndicesFromStdin(c, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if want := "idx-1,idx-2,idx-3"; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("positional args are rejected", func(t *testing.T) {
		c := &cobra.Command{}
		c.SetIn(strings.NewReader("from-stdin\n"))
		if _, err := cmd.ReadIndicesFromStdin(c, []string{"from-args"}); err == nil {
			t.Error("expected an error when positional args are given")
		}
	})

	t.Run("empty stdin returns empty string", func(t *testing.T) {
		c := &cobra.Command{}
		c.SetIn(strings.NewReader(""))
		got, err := cmd.ReadIndicesFromStdin(c, nil)
		if err != nil || got != "" {
			t.Errorf("got %q, %v", got, err)
		}
	})

	t.Run("read error is returned", func(t *testing.T) {
		c := &cobra.Command{}
		c.SetIn(failingReader{})
		if _, err := cmd.ReadIndicesFromStdin(c, nil); err == nil {
			t.Error("expected an error from a failing reader")
		}
	})
}
