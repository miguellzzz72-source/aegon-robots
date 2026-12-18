//go:build windows

package server

import (
	"go.aegonrobots.com/rdk/gostream"
)

func makeStreamConfig() gostream.StreamConfig {
	// TODO(AEGON-1771): support video on windows
	return gostream.StreamConfig{}
}
