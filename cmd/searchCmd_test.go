package cmd

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
)

func rawFields(t *testing.T, m map[string]string) map[string]json.RawMessage {
	t.Helper()
	out := make(map[string]json.RawMessage, len(m))
	for k, v := range m {
		out[k] = json.RawMessage(v)
	}
	return out
}

func TestKeysSorted(t *testing.T) {
	tests := []struct {
		name string
		in   map[string][]string
		want []string
	}{
		{"empty", map[string][]string{}, []string{}},
		{"single", map[string][]string{"a": nil}, []string{"a"}},
		{"unsorted", map[string][]string{"c": nil, "a": nil, "b": nil}, []string{"a", "b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KeysSorted(tt.in)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnmarshalValues(t *testing.T) {
	t.Run("valid arrays", func(t *testing.T) {
		in := []map[string]json.RawMessage{
			rawFields(t, map[string]string{"name": `["alice"]`, "tags": `["x","y"]`}),
			rawFields(t, map[string]string{"name": `["bob"]`, "tags": `[]`}),
		}
		got := unmarshalValues(in)
		want := []map[string][]string{
			{"name": {"alice"}, "tags": {"x", "y"}},
			{"name": {"bob"}, "tags": {}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("invalid json for a field yields error text", func(t *testing.T) {
		in := []map[string]json.RawMessage{
			rawFields(t, map[string]string{"count": `42`}), // not a string array
		}
		got := unmarshalValues(in)
		if len(got) != 1 || len(got[0]["count"]) != 1 || got[0]["count"][0] == "" {
			t.Fatalf("expected a single non-empty error message, got %v", got)
		}
	})

	t.Run("empty input", func(t *testing.T) {
		if got := unmarshalValues(nil); len(got) != 0 {
			t.Errorf("expected empty result, got %v", got)
		}
	})
}

func TestProcessTab(t *testing.T) {
	t.Run("empty results returns error", func(t *testing.T) {
		var buf bytes.Buffer
		if err := processTab(nil, &buf); err == nil {
			t.Error("expected error for empty results")
		}
	})

	t.Run("header sorted and rows joined", func(t *testing.T) {
		in := []map[string]json.RawMessage{
			rawFields(t, map[string]string{"b": `["2"]`, "a": `["1"]`, "c": `["x","y"]`}),
			rawFields(t, map[string]string{"b": `["4"]`, "a": `["3"]`, "c": `["z"]`}),
		}
		var buf bytes.Buffer
		if err := processTab(in, &buf); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
		if len(lines) != 3 {
			t.Fatalf("expected 3 lines, got %d: %q", len(lines), buf.String())
		}
		want := [][]string{
			{"a", "b", "c"},
			{"1", "2", "xy"}, // multi values are concatenated without separator
			{"3", "4", "z"},
		}
		for i, l := range lines {
			if got := strings.Fields(l); !reflect.DeepEqual(got, want[i]) {
				t.Errorf("line %d: got %v, want %v", i, got, want[i])
			}
		}
	})
}

func TestProcessResponse(t *testing.T) {
	hit := func(id string, fields map[string]string) types.Hit {
		h := types.Hit{Id_: &id}
		if fields != nil {
			h.Fields = make(map[string]json.RawMessage, len(fields))
			for k, v := range fields {
				h.Fields[k] = json.RawMessage(v)
			}
		}
		return h
	}
	newResp := func(hits ...types.Hit) *search.Response {
		r := search.NewResponse()
		r.Hits.Hits = hits
		return r
	}

	t.Run("no fields encodes whole response", func(t *testing.T) {
		r := newResp(hit("1", nil))
		var buf bytes.Buffer
		if err := processResponse(r, SearchFlags{}, &buf); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
			t.Fatalf("output is not valid json: %v", err)
		}
		if _, ok := decoded["hits"]; !ok {
			t.Errorf("expected 'hits' key in output, got %s", buf.String())
		}
	})

	t.Run("fields json output", func(t *testing.T) {
		r := newResp(
			hit("1", map[string]string{"name": `["a"]`}),
			hit("2", map[string]string{"name": `["b"]`}),
		)
		var buf bytes.Buffer
		if err := processResponse(r, SearchFlags{Fields: []string{"name"}, Size: 2}, &buf); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var got []map[string][]string
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("output is not valid json: %v", err)
		}
		want := []map[string][]string{{"name": {"a"}}, {"name": {"b"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("fields json output reversed", func(t *testing.T) {
		r := newResp(
			hit("1", map[string]string{"name": `["a"]`}),
			hit("2", map[string]string{"name": `["b"]`}),
		)
		var buf bytes.Buffer
		if err := processResponse(r, SearchFlags{Fields: []string{"name"}, Size: 2, Reverse: true}, &buf); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var got []map[string][]string
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("output is not valid json: %v", err)
		}
		want := []map[string][]string{{"name": {"b"}}, {"name": {"a"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})

	t.Run("fields tabular output", func(t *testing.T) {
		r := newResp(hit("1", map[string]string{"name": `["a"]`, "age": `["3"]`}))
		var buf bytes.Buffer
		if err := processResponse(r, SearchFlags{Fields: []string{"name", "age"}, Size: 1, Tabular: true}, &buf); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
		if len(lines) != 2 {
			t.Fatalf("expected 2 lines, got %q", buf.String())
		}
		if got, want := strings.Fields(lines[0]), []string{"age", "name"}; !reflect.DeepEqual(got, want) {
			t.Errorf("header: got %v, want %v", got, want)
		}
		if got, want := strings.Fields(lines[1]), []string{"3", "a"}; !reflect.DeepEqual(got, want) {
			t.Errorf("row: got %v, want %v", got, want)
		}
	})

	t.Run("fields requested but no hits returns error", func(t *testing.T) {
		var buf bytes.Buffer
		err := processResponse(newResp(), SearchFlags{Fields: []string{"name"}}, &buf)
		if err == nil {
			t.Error("expected error when there are no results")
		}
	})
}
