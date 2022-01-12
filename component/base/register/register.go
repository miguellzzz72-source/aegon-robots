// Package register registers all relevant bases and also subtype specific functions
package register

import (
	"go.aegonrobots.com/rdk/component/base"

	// register fake base.
	_ "go.aegonrobots.com/rdk/component/base/fake"

	// register four-wheel and generic wheeled bases.
	_ "go.aegonrobots.com/rdk/component/base/wheeled"
	"go.aegonrobots.com/rdk/registry"
)

func init() {
	registry.RegisterResourceSubtype(base.Subtype, registry.ResourceSubtype{
		Reconfigurable: base.WrapWithReconfigurable,
	})
}
