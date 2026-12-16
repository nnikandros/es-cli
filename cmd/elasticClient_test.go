package cmd

import (
	"reflect"
	"testing"
)

func TestCheckHosts(t *testing.T) {
	tests := []struct {
		name  string
		hosts string
		want  []string
	}{
		{"single host", "https://localhost:9200", []string{"https://localhost:9200"}},
		{"multiple hosts", "https://a:9200,https://b:9200", []string{"https://a:9200", "https://b:9200"}},
		// current behaviour: an unset variable yields a single empty address
		{"empty", "", []string{""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ES_HOSTS", tt.hosts)
			if got := checkHosts(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
