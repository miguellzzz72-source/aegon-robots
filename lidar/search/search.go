// +build !linux,!darwin

package search

import "go.aegonrobots.com/robotcore/api"

func Devices() []api.ComponentConfig {
	return nil
}
