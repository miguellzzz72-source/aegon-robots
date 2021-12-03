// Package register registers all relevant IMUs and also subtype specific functions
package register

import (
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"

	"go.aegonrobots.com/core/component/imu"
	_ "go.aegonrobots.com/core/component/imu/fake" // for imu
	_ "go.aegonrobots.com/core/component/imu/wit"  // for imu
)

func init() {
	registry.RegisterResourceSubtype(imu.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return imu.WrapWithReconfigurable(r)
		},
	})
}
