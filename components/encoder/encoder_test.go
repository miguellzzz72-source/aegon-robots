package encoder_test

import (
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/encoder"
	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestFromRobot(t *testing.T) {
	r := &inject.Robot{}
	rs := map[resource.Name]resource.Resource{
		encoder.Named("e1"): inject.NewEncoder("e1"),
		generic.Named("g"):  inject.NewGenericComponent("g"),
	}
	r.MockResourcesFromMap(rs)

	expected := []string{"e1"}
	testutils.VerifySameElements(t, encoder.NamesFromRobot(r), expected)

	_, err := encoder.FromProvider(r, "e1")
	test.That(t, err, test.ShouldBeNil)

	_, err = encoder.FromProvider(r, "e0")
	test.That(t, err, test.ShouldNotBeNil)

	_, err = encoder.FromProvider(r, "g")
	test.That(t, err, test.ShouldNotBeNil)
}
