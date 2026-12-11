package test

import (
	"testing"

	"escobra/cmd"

	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
)

func TestBuildIdQuery(t *testing.T) {
	if q := cmd.BuildIdQuery(nil); q != nil {
		t.Errorf("expected nil for no ids, got %+v", q)
	}
	q := cmd.BuildIdQuery([]string{"1", "2"})
	if q == nil || q.Ids == nil || len(q.Ids.Values) != 2 {
		t.Fatalf("unexpected query %+v", q)
	}
}

// BuildTermsQuery and BuildTermLevelQuery currently share behaviour.
func TestTermQueries(t *testing.T) {
	builders := map[string]func(string, []string) *types.Query{
		"BuildTermsQuery":     cmd.BuildTermsQuery,
		"BuildTermLevelQuery": cmd.BuildTermLevelQuery,
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			if q := build("f", nil); q != nil {
				t.Errorf("expected nil for no values")
			}

			q := build("f", []string{"a"})
			if q == nil || q.Term == nil || q.Terms != nil {
				t.Fatalf("expected term query, got %+v", q)
			}
			if _, ok := q.Term["f"]; !ok {
				t.Errorf("term for field f missing: %+v", q.Term)
			}

			q = build("f", []string{"a", "b"})
			if q == nil || q.Terms == nil || q.Term != nil {
				t.Fatalf("expected terms query, got %+v", q)
			}
			if vals, ok := q.Terms.TermsQuery["f"].([]string); !ok || len(vals) != 2 {
				t.Errorf("unexpected terms %+v", q.Terms.TermsQuery)
			}
		})
	}
}

func TestBuildFilterQuery(t *testing.T) {
	q := cmd.BuildFilterQuery("f", []string{"a", "b"})
	if q == nil || q.Bool == nil || len(q.Bool.Filter) != 1 {
		t.Fatalf("unexpected query %+v", q)
	}
	if q.Bool.Filter[0].Terms == nil {
		t.Error("expected terms inside filter")
	}
}

func TestBoolBuilders(t *testing.T) {
	a := cmd.BuildTermsQuery("f", []string{"a"})
	b := cmd.BuildTermsQuery("g", []string{"b"})
	list := []types.Query{*a, *b}

	t.Run("MustQuery", func(t *testing.T) {
		q := cmd.MustQuery(a, b)
		if q.Bool == nil || len(q.Bool.Must) != 2 || len(q.Bool.Should) != 0 {
			t.Errorf("unexpected %+v", q.Bool)
		}
	})
	t.Run("MustQueryV2", func(t *testing.T) {
		q := cmd.MustQueryV2(list)
		if q.Bool == nil || len(q.Bool.Must) != 2 {
			t.Errorf("unexpected %+v", q.Bool)
		}
	})
	t.Run("ShouldQuery", func(t *testing.T) {
		q := cmd.ShouldQuery(a, b)
		if q.Bool == nil || len(q.Bool.Should) != 2 || len(q.Bool.Must) != 0 {
			t.Errorf("unexpected %+v", q.Bool)
		}
	})
	t.Run("ShouldQueryV2", func(t *testing.T) {
		q := cmd.ShouldQueryV2(list)
		if q.Bool == nil || len(q.Bool.Should) != 2 {
			t.Errorf("unexpected %+v", q.Bool)
		}
	})
}
