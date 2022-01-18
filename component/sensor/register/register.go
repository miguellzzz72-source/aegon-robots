// Package register registers all relevant Sensors and also subtype specific functions
package register

import (
	"go.aegonrobots.com/rdk/component/sensor"

	// for Sensors.
	_ "go.aegonrobots.com/rdk/component/sensor/fake"
	"go.aegonrobots.com/rdk/registry"
)

func init() {
	registry.RegisterResourceSubtype(sensor.Subtype, registry.ResourceSubtype{
		Reconfigurable: sensor.WrapWithReconfigurable,
	})
}
