//go:build no_cgo && !android

package server

import (
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
)

func createRobotOptions() []robotimpl.Option {
	return []robotimpl.Option{}
}
