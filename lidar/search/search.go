// +build !linux,!darwin

package search

import (
	"go.aegonrobots.com/robotcore/lidar"
)

func Devices() []lidar.DeviceDescription {
	return nil
}
