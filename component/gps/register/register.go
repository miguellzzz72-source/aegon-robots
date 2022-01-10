// Package register registers all relevant GPSs and also subtype specific functions
package register

import (
	"go.aegonrobots.com/rdk/component/gps"

	// for GPSs.
	_ "go.aegonrobots.com/rdk/component/gps/fake"
	_ "go.aegonrobots.com/rdk/component/gps/merge"
	_ "go.aegonrobots.com/rdk/component/gps/nmea"
	"go.aegonrobots.com/rdk/registry"
)

func init() {
	registry.RegisterResourceSubtype(gps.Subtype, registry.ResourceSubtype{
		Reconfigurable: gps.WrapWithReconfigurable,
	})
}
