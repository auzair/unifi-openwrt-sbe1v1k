package main

import (
	"testing"
	"time"
)

func TestInformWait(t *testing.T) {
	for _, tt := range []struct{ interval, elapsed, want time.Duration }{
		{10 * time.Second, 3 * time.Second, 7 * time.Second},
		{time.Second, 2 * time.Second, 500 * time.Millisecond},
		{10 * time.Second, 0, 10 * time.Second},
	} {
		if got := informWait(tt.interval, tt.elapsed); got != tt.want {
			t.Errorf("wait %s, want %s", got, tt.want)
		}
	}
}
