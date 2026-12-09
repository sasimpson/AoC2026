package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var data = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func TestTopThreeProduct(t *testing.T) {
	tests := []struct {
		name   string
		order  bool
		result int
	}{
		{"desc", false, 186276},
		{"asc", true, 193050},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := topThreeProduct(data, tt.order)
			assert.Equal(t, tt.result, got)
		})
	}

}
