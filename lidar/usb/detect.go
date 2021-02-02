// +build !linux,!darwin

package usb

import (
	"github.com/aegonrobotics/robotcore/lidar"
)

func DetectDevices() []lidar.DeviceDescription {
	return nil
}
