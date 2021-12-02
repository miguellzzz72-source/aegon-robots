// Package register registers all relevant cameras and also subtype specific functions
package register

import (
	"go.aegonrobots.com/core/component/camera"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"

	_ "go.aegonrobots.com/core/component/camera/fake"        // for camera
	_ "go.aegonrobots.com/core/component/camera/gopro"       // for camera
	_ "go.aegonrobots.com/core/component/camera/imagesource" // for camera
	_ "go.aegonrobots.com/core/component/camera/velodyne"    // for camera
)

func init() {
	registry.RegisterResourceSubtype(camera.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return camera.WrapWithReconfigurable(r)
		},
	})
}
