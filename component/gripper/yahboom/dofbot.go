package yahboom

import (
	"context"
	_ "embed" // for embedding model file
	"fmt"

	"github.com/go-errors/errors"

	"go.aegonrobots.com/core/component/gripper"
	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/robot"
	"go.aegonrobots.com/core/utils"

	"github.com/edaniels/golog"
)

func init() {
	registry.RegisterComponent(gripper.Subtype, "yahboom-dofbot", registry.Component{
		Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (interface{}, error) {
			armName := config.Attributes.String("arm")
			if armName == "" {
				return nil, errors.New("yahboom-dofbot gripper needs an arm")
			}
			myArm, ok := r.ArmByName(armName)
			if !ok {
				return nil, errors.New("yahboom-dofbot gripper can't find arm")
			}

			goodArm, ok := utils.UnwrapProxy(myArm).(gripper.Gripper)
			if !ok {
				return nil, fmt.Errorf("yahboom-dofbot gripper got not a dofbot arm, got %T", myArm)
			}

			return goodArm, nil
		},
	})

}
