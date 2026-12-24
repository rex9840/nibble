package main

import (
	"reflect"
	"testing"
)

func TestWrap(t *testing.T) {
	got := wrap("First meal. Crumbs everywhere.", 22)
	if want := []string{"First meal. Crumbs", "everywhere."}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}
