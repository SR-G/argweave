package preparse

import (
	"reflect"
	"testing"
)

func TestLegacyFlags(t *testing.T) {
	in := []string{"-verbose", "-port=80", "--keep", "-v", "-p=1", "-10", "-", "file", "--", "-raw", "-x=1"}
	want := []string{"--verbose", "--port=80", "--keep", "-v", "-p=1", "-10", "-", "file", "--", "-raw", "-x=1"}
	got, err := LegacyFlags(in)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
	if in[0] != "-verbose" {
		t.Fatal("input mutated")
	}
}
