//go:build arm || windows

package builtin

import (
	"context"

	"github.com/edaniels/golog"
	"github.com/pkg/errors"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot"
	"go.aegonrobots.com/rdk/services/vision"
)

func init() {
	resource.RegisterService(vision.Subtype, resource.DefaultServiceModel, registry.Resource{
		RobotConstructor: func(ctx context.Context, r robot.Robot, c resource.Config, logger golog.Logger) (resource.Resource, error) {
			return nil, errors.New("not supported on 32 bit ARM or Windows")
		},
	})
	resource.RegisterServiceAttributeMapConverter(vision.Subtype, resource.DefaultServiceModel,
		func(attributeMap utils.AttributeMap) (interface{}, error) {
			return nil, errors.New("not supported on 32 bit ARM or Windows")
		},
		&vision.Config{},
	)
}
