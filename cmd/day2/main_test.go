package main

import (
	"iter"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_runProgram(t *testing.T) {
	tests := []struct {
		program  string
		wantDist int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			dist := runProgram(tt.program)
			assert.Equal(t, tt.wantDist, dist)
		})
	}
}

func Test_getDistance(t *testing.T) {

	tests := []struct {
		name     string
		start    string
		command  string
		wantDist int
	}{
		{
			name:     "r:0:1",
			start:    "r",
			command:  "o",
			wantDist: 1,
		}, {
			name:     "o:b:3",
			start:    "o",
			command:  "b",
			wantDist: 3,
		}, {
			name:     "b:b:6",
			start:    "b",
			command:  "b",
			wantDist: 6,
		}, {
			name:     "v:b:5",
			start:    "v",
			command:  "b",
			wantDist: 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dist := getDistance(tt.command, tt.start)
			assert.Equal(t, tt.wantDist, dist)
		})
	}
}

// take collects the first n values from seq.
func take(seq iter.Seq[string], n int) string {
	var got string
	for c := range seq {
		if len(got) == n {
			break
		}
		got += c
	}
	return got
}

func TestWaypointIter(t *testing.T) {
	tests := []struct {
		name  string
		start string
		want  string
	}{
		{"starts after r", "r", "oygbvroygbvroy"},
		{"starts after a mid-sequence letter", "g", "bvroygbvroygbv"},
		{"starts after v by wrapping to r", "v", "roygbvroygbvro"},
		{"empty start falls back to r", "", "roygbvroygbvro"},
		{"unknown start falls back to r", "x", "roygbvroygbvro"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, take(waypointIter(tt.start), len(tt.want)))
		})
	}

	t.Run("each range restarts after start", func(t *testing.T) {
		seq := waypointIter("y")
		assert.Equal(t, "gbv", take(seq, 3))
		assert.Equal(t, "gbv", take(seq, 3))
	})

	t.Run("pull iterator returns next character on each call", func(t *testing.T) {
		next, stop := iter.Pull(waypointIter("b"))
		defer stop()

		for _, want := range []string{"v", "r", "o", "y"} {
			c, ok := next()
			assert.True(t, ok)
			assert.Equal(t, want, c)
		}
	})
}
