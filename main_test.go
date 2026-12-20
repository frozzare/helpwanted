package main

import (
	"testing"
	"time"
)

func TestFormatTime(t *testing.T) {
	ts := time.Date(2017, time.May, 19, 3, 19, 3, 0, time.UTC)

	got := formatTime(ts)
	want := "2017-05-19 03:19:03"

	if got != want {
		t.Fatalf("formatTime() = %q, want %q", got, want)
	}
}
