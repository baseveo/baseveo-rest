package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/baseveo/baseveo-rest/internal/config"
)

func TestTheSizeOfThePool(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		setting  int32
		expected int32
	}{
		{name: "a small server", url: "postgres://x?pool_max_conns=4", expected: 16},
		{name: "a server of 32 CPUs", url: "postgres://x?pool_max_conns=32", expected: 32},
		{name: "fewer on request", url: "postgres://x", setting: 5, expected: 5},
		{name: "more on request", url: "postgres://x", setting: 50, expected: 50},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sized, err := poolConfig(config.Config{DatabaseURL: test.url, MaxConnections: test.setting})

			require.NoError(t, err)
			assert.Equal(t, test.expected, sized.MaxConns)
		})
	}
}
