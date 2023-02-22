package robot_test

import (
	"testing"

	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/arm"
	"go.aegonrobots.com/rdk/components/gantry"
	"go.aegonrobots.com/rdk/components/sensor"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot"
	"go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
	rutils "go.aegonrobots.com/rdk/utils"
)

var (
	button1 = resource.NewName(resource.ResourceNamespaceRDK, resource.ResourceTypeComponent, resource.SubtypeName("button"), "arm1")

	armNames    = []resource.Name{arm.Named("arm1"), arm.Named("arm2"), arm.Named("remote:arm1")}
	buttonNames = []resource.Name{button1}
	sensorNames = []resource.Name{sensor.Named("sensor1")}
)

func setupInjectRobot() *inject.Robot {
	arm3 := &mock{Name: "arm3"}
	r := &inject.Robot{}
	r.ResourceByNameFunc = func(name resource.Name) (interface{}, error) {
		if name.Name == "arm2" {
			return nil, rutils.NewResourceNotFoundError(name)
		}
		if name.Name == "arm3" {
			return arm3, nil
		}

		return "here", nil
	}
	r.ResourceNamesFunc = func() []resource.Name {
		return testutils.ConcatResourceNames(
			armNames,
			buttonNames,
			sensorNames,
		)
	}

	return r
}

func TestAllResourcesByName(t *testing.T) {
	r := setupInjectRobot()

	resources := robot.AllResourcesByName(r, "arm1")
	test.That(t, resources, test.ShouldResemble, []interface{}{"here", "here"})

	resources = robot.AllResourcesByName(r, "remote:arm1")
	test.That(t, resources, test.ShouldResemble, []interface{}{"here"})

	test.That(t, func() { robot.AllResourcesByName(r, "arm2") }, test.ShouldPanic)

	resources = robot.AllResourcesByName(r, "sensor1")
	test.That(t, resources, test.ShouldResemble, []interface{}{"here"})

	resources = robot.AllResourcesByName(r, "blah")
	test.That(t, resources, test.ShouldBeEmpty)
}

func TestNamesFromRobot(t *testing.T) {
	r := setupInjectRobot()

	names := robot.NamesBySubtype(r, gantry.Subtype)
	test.That(t, names, test.ShouldBeEmpty)

	names = robot.NamesBySubtype(r, sensor.Subtype)
	test.That(t, utils.NewStringSet(names...), test.ShouldResemble, utils.NewStringSet(testutils.ExtractNames(sensorNames...)...))

	names = robot.NamesBySubtype(r, arm.Subtype)
	test.That(t, utils.NewStringSet(names...), test.ShouldResemble, utils.NewStringSet(testutils.ExtractNames(armNames...)...))
}

func TestResourceFromRobot(t *testing.T) {
	r := setupInjectRobot()

	res, err := robot.ResourceFromRobot[arm.Arm](r, arm.Named("arm3"))
	test.That(t, err, test.ShouldBeNil)
	test.That(t, res, test.ShouldNotBeNil)

	res, err = robot.ResourceFromRobot[arm.Arm](r, arm.Named("arm5"))
	test.That(t, err, test.ShouldBeError, robot.NewUnimplementedInterfaceError[arm.Arm]("string"))
	test.That(t, res, test.ShouldBeNil)

	res, err = robot.ResourceFromRobot[arm.Arm](r, arm.Named("arm2"))
	test.That(t, err, test.ShouldBeError, rutils.NewResourceNotFoundError(arm.Named("arm2")))
	test.That(t, res, test.ShouldBeNil)
}

type mock struct {
	arm.Arm
	Name string
}
