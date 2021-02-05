package compass

import "github.com/aegonrobotics/robotcore/sensor"

type Device interface {
	sensor.Device
	Heading() (float64, error)
	StartCalibration() error
	StopCalibration() error
}

type DeviceType string

const (
	DeviceTypeUnknown = "unknown"
	DeviceTypeFake    = "fake"
)

type DeviceDescription struct {
	Type DeviceType
	Path string
}
