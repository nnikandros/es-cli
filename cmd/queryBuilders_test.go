package cmd

import (
	"reflect"
	"testing"

	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
)

func TestMustQueryV2(t *testing.T) {
	qs := []types.Query{*BuildIdQuery([]string{"1"}), *BuildIdQuery([]string{"2"})}
	got := MustQueryV2(qs)
	if got == nil || got.Bool == nil {
		t.Fatal("expected a bool query")
	}
	if !reflect.DeepEqual(got.Bool.Must, qs) {
		t.Errorf("Must: got %v, want %v", got.Bool.Must, qs)
	}
	if len(got.Bool.Should) != 0 || len(got.Bool.Filter) != 0 {
		t.Error("only Must should be populated")
	}
}

func TestShouldQueryV2(t *testing.T) {
	qs := []types.Query{*BuildIdQuery([]string{"1"}), *BuildIdQuery([]string{"2"})}
	got := ShouldQueryV2(qs)
	if got == nil || got.Bool == nil {
		t.Fatal("expected a bool query")
	}
	if !reflect.DeepEqual(got.Bool.Should, qs) {
		t.Errorf("Should: got %v, want %v", got.Bool.Should, qs)
	}
	if len(got.Bool.Must) != 0 || len(got.Bool.Filter) != 0 {
		t.Error("only Should should be populated")
	}
}

func TestBoolV2EmptyInput(t *testing.T) {
	if q := MustQueryV2(nil); q == nil || q.Bool == nil || len(q.Bool.Must) != 0 {
		t.Errorf("MustQueryV2(nil) unexpected result: %+v", q)
	}
	if q := ShouldQueryV2(nil); q == nil || q.Bool == nil || len(q.Bool.Should) != 0 {
		t.Errorf("ShouldQueryV2(nil) unexpected result: %+v", q)
	}
}

// RangeQuery currently ignores its arguments and always returns a single
// date range entry; this test pins that shape.
func TestRangeQuery(t *testing.T) {
	got := RangeQuery("@timestamp", "now-1h", "now")
	if len(got) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(got))
	}
	for _, v := range got {
		drq, ok := v.(types.DateRangeQuery)
		if !ok {
			t.Fatalf("expected DateRangeQuery, got %T", v)
		}
		if drq.Gte == nil || *drq.Gte != "now" {
			t.Errorf("expected Gte to be \"now\", got %v", drq.Gte)
		}
	}
}
