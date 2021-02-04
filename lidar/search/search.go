// +build !linux,!darwin

package search

import (
	"github.com/aegonrobotics/robotcore/lidar"
)

func Devices() ([]lidar.DeviceDescription, error) {
	return nil, nil
}
