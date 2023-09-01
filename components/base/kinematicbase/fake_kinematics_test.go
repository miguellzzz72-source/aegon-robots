package kinematicbase

import (
	"context"
	"testing"

	"github.com/edaniels/golog"
	geo "github.com/kellydunn/golang-geo"
	"go.aegonrobots.com/test"

	fakebase "go.aegonrobots.com/rdk/components/base/fake"
	"go.aegonrobots.com/rdk/components/movementsensor"
	"go.aegonrobots.com/rdk/referenceframe"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/motion"
	"go.aegonrobots.com/rdk/spatialmath"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestNewFakeKinematics(t *testing.T) {
	conf := resource.Config{
		Name: "test",
		Frame: &referenceframe.LinkConfig{
			Parent: referenceframe.World,
			Geometry: &spatialmath.GeometryConfig{
				R: 10,
			},
		},
	}

	ctx := context.Background()
	logger := golog.NewTestLogger(t)
	b, err := fakebase.NewBase(ctx, resource.Dependencies{}, conf, logger)
	test.That(t, err, test.ShouldBeNil)
	ms := inject.NewMovementSensor("test")
	ms.PositionFunc = func(ctx context.Context, extra map[string]interface{}) (*geo.Point, float64, error) {
		return geo.NewPoint(0, 0), 0, nil
	}
	ms.CompassHeadingFunc = func(ctx context.Context, extra map[string]interface{}) (float64, error) {
		return 0, nil
	}
	ms.PropertiesFunc = func(ctx context.Context, extra map[string]interface{}) (*movementsensor.Properties, error) {
		return &movementsensor.Properties{CompassHeadingSupported: true}, nil
	}
	localizer := motion.NewMovementSensorLocalizer(ms, geo.NewPoint(0, 0), spatialmath.NewZeroPose())
	limits := []referenceframe.Limit{{Min: -100, Max: 100}, {Min: -100, Max: 100}}

	options := NewKinematicBaseOptions()
	options.PositionOnlyMode = false
	kb, err := WrapWithFakeKinematics(ctx, b.(*fakebase.Base), localizer, limits, options)
	test.That(t, err, test.ShouldBeNil)
	expected := referenceframe.FloatsToInputs([]float64{10, 11})
	test.That(t, kb.GoToInputs(ctx, expected), test.ShouldBeNil)
	inputs, err := kb.CurrentInputs(ctx)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, inputs, test.ShouldResemble, expected)
}
