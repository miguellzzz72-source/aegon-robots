package motor_test

import (
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/components/motor"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	testMotorName = "motor1"
	failMotorName = "motor2"
	fakeMotorName = "motor3"
)

func TestFromRobot(t *testing.T) {
	r := &inject.Robot{}
	rs := map[resource.Name]resource.Resource{
		motor.Named("m1"):  inject.NewMotor("m1"),
		motor.Named("m2"):  inject.NewMotor("m2"),
		generic.Named("g"): inject.NewGenericComponent("g"),
	}
	r.MockResourcesFromMap(rs)

	expected := []string{"m1", "m2"}
	testutils.VerifySameElements(t, motor.NamesFromRobot(r), expected)

	_, err := motor.FromProvider(r, "m1")
	test.That(t, err, test.ShouldBeNil)

	_, err = motor.FromProvider(r, "m2")
	test.That(t, err, test.ShouldBeNil)

	_, err = motor.FromProvider(r, "m0")
	test.That(t, err, test.ShouldNotBeNil)

	_, err = motor.FromProvider(r, "g")
	test.That(t, err, test.ShouldNotBeNil)
}
