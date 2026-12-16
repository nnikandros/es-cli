package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types/enums/sortorder"
	"github.com/spf13/cobra"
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

func TestBuildSearchRequest(t *testing.T) {
	terms := []EsFieldsConfig{{Name: "env", Value: []string{"prod"}}}

	t.Run("size and no query by default", func(t *testing.T) {
		req := buildSearchRequest(SearchFlags{Size: 5})
		if req.Size == nil || *req.Size != 5 {
			t.Errorf("size: got %v, want 5", req.Size)
		}
		if req.Query != nil || len(req.Sort) != 0 || len(req.Fields) != 0 {
			t.Errorf("expected bare request, got %+v", req)
		}
	})

	t.Run("sort by is descending per field", func(t *testing.T) {
		req := buildSearchRequest(SearchFlags{SortBy: []string{"@timestamp", "created"}})
		if len(req.Sort) != 2 {
			t.Fatalf("expected 2 sort entries, got %d", len(req.Sort))
		}
		so, ok := req.Sort[0].(types.SortOptions)
		if !ok {
			t.Fatalf("unexpected sort type %T", req.Sort[0])
		}
		fs, ok := so.SortOptions["@timestamp"]
		if !ok || fs.Order == nil || *fs.Order != sortorder.Desc {
			t.Errorf("expected desc order on @timestamp, got %+v", so.SortOptions)
		}
	})

	t.Run("fields disable source", func(t *testing.T) {
		req := buildSearchRequest(SearchFlags{Fields: []string{"a", "b"}})
		if len(req.Fields) != 2 || req.Fields[0].Field != "a" || req.Fields[1].Field != "b" {
			t.Errorf("unexpected fields %+v", req.Fields)
		}
		if req.Source_ != false {
			t.Errorf("expected _source=false, got %v", req.Source_)
		}
	})

	t.Run("id only", func(t *testing.T) {
		q := buildSearchRequest(SearchFlags{Id: []string{"1"}}).Query
		if q == nil || q.Ids == nil || q.Bool != nil {
			t.Errorf("expected plain ids query, got %+v", q)
		}
	})

	t.Run("filter only", func(t *testing.T) {
		q := buildSearchRequest(SearchFlags{Filter: true, FieldsTermsMap: terms}).Query
		if q == nil || q.Bool == nil || len(q.Bool.Filter) != 1 || q.Bool.Filter[0].Term == nil {
			t.Errorf("expected bool filter with one term, got %+v", q)
		}
	})

	t.Run("id and filter are both kept", func(t *testing.T) {
		q := buildSearchRequest(SearchFlags{Id: []string{"1"}, Filter: true, FieldsTermsMap: terms}).Query
		if q == nil || q.Bool == nil || len(q.Bool.Filter) != 2 {
			t.Fatalf("expected bool filter with 2 clauses, got %+v", q)
		}
		var hasIds, hasTerm bool
		for _, c := range q.Bool.Filter {
			hasIds = hasIds || c.Ids != nil
			hasTerm = hasTerm || c.Term != nil
		}
		if !hasIds || !hasTerm {
			t.Errorf("expected both ids and term clauses, got %+v", q.Bool.Filter)
		}
	})
}

// buildQuery only attaches the request to the client; no network call is made.
func TestBuildQueryAttachesRequest(t *testing.T) {
	es, err := elasticsearch.NewTypedClient(elasticsearch.Config{Addresses: []string{"http://localhost:9200"}})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	req, err := buildQuery(es, "idx", SearchFlags{Size: 1, Id: []string{"1"}}).HttpRequest(context.Background())
	if err != nil {
		t.Fatalf("HttpRequest: %v", err)
	}
	if !strings.Contains(req.URL.Path, "idx") {
		t.Errorf("expected index in path, got %s", req.URL.Path)
	}
	var body map[string]any
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := body["query"]; !ok {
		t.Errorf("expected query in body, got %v", body)
	}
}

func TestSearchFlagsIdAndFilterMutuallyExclusive(t *testing.T) {
	run := func(args ...string) error {
		c := addSearchFlags(&cobra.Command{Use: "search", RunE: func(*cobra.Command, []string) error { return nil }}, []byte("fields: []"))
		c.SetArgs(args)
		c.SetOut(io.Discard)
		c.SetErr(io.Discard)
		return c.Execute()
	}

	if err := run("--id", "1", "--filter"); err == nil {
		t.Error("expected error when --id and --filter are both set")
	}
	if err := run("--id", "1"); err != nil {
		t.Errorf("--id alone should work, got %v", err)
	}
	if err := run("--filter"); err != nil {
		t.Errorf("--filter alone should work, got %v", err)
	}
}
