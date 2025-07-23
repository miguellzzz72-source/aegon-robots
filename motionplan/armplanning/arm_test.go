package armplanning_test

import (
	"context"
	"testing"

	"github.com/golang/geo/r3"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/arm"
	"go.aegonrobots.com/rdk/components/arm/fake"
	_ "go.aegonrobots.com/rdk/components/register"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/motionplan/armplanning"
	"go.aegonrobots.com/rdk/referenceframe"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/spatialmath"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestOOBArmMotion(t *testing.T) {
	logger := logging.NewTestLogger(t)
	cfg := resource.Config{
		Name:  arm.API.String(),
		Model: resource.DefaultModelFamily.WithModel("ur5e"),
		ConvertedAttributes: &fake.Config{
			ArmModel: "ur5e",
		},
	}

	// instantiate out of bounds arm
	notReal, err := fake.NewArm(context.Background(), nil, cfg, logger)
	test.That(t, err, test.ShouldBeNil)
	OOBFloats := []float64{0, 0, 0, 0, 0, 720}
	injectedArm := &inject.Arm{
		Arm: notReal,
		JointPositionsFunc: func(ctx context.Context, extra map[string]interface{}) ([]referenceframe.Input, error) {
			return referenceframe.FloatsToInputs(OOBFloats), nil
		},
		CurrentInputsFunc: func(ctx context.Context) ([]referenceframe.Input, error) {
			return referenceframe.FloatsToInputs(OOBFloats), nil
		},
	}

	t.Run("EndPosition works when OOB", func(t *testing.T) {
		pose, err := injectedArm.EndPosition(context.Background(), nil)
		test.That(t, err, test.ShouldBeNil)
		test.That(t, pose, test.ShouldNotBeNil)
	})

	t.Run("MoveArm fails when OOB", func(t *testing.T) {
		pose := spatialmath.NewPoseFromPoint(r3.Vector{200, 200, 200})
		err := armplanning.MoveArm(context.Background(), logger, injectedArm, pose)
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, err.Error(), test.ShouldContainSubstring, referenceframe.OOBErrString)
	})

	t.Run("MoveToJointPositions fails OOB and moving further OOB", func(t *testing.T) {
		err := injectedArm.MoveToJointPositions(context.Background(), referenceframe.FloatsToInputs([]float64{0, 0, 0, 0, 0, 900}), nil)
		test.That(t, err, test.ShouldNotBeNil)
	})

	t.Run("MoveToJointPositions succeeds when OOB and moving further in-bounds", func(t *testing.T) {
		err := injectedArm.MoveToJointPositions(context.Background(), referenceframe.FloatsToInputs([]float64{0, 0, 0, 0, 0, 0}), nil)
		test.That(t, err, test.ShouldBeNil)
	})
}
