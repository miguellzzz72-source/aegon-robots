package objectsegmentation

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/component/camera"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/utils"
	"go.aegonrobots.com/rdk/vision"
)

func TestSegmenterRegistry(t *testing.T) {
	fn := func(ctx context.Context, c camera.Camera, parameters config.AttributeMap) ([]*vision.Object, error) {
		return []*vision.Object{vision.NewEmptyObject()}, nil
	}
	params := struct {
		VariableOne int    `json:"int_var"`
		VariableTwo string `json:"string_var"`
	}{}
	fnName := "x"
	// no segmenter
	test.That(t, func() { RegisterSegmenter(fnName, SegmenterRegistration{nil, []utils.TypedName{}}) }, test.ShouldPanic)
	// success
	RegisterSegmenter(fnName, SegmenterRegistration{fn, utils.JSONTags(params)})
	// segmenter names
	names := SegmenterNames()
	test.That(t, names, test.ShouldNotBeNil)
	test.That(t, names, test.ShouldContain, fnName)
	// look up
	creator, err := SegmenterLookup(fnName)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, creator.Segmenter, test.ShouldEqual, fn)
	test.That(t, creator.Parameters, test.ShouldResemble, []utils.TypedName{{"int_var", "int"}, {"string_var", "string"}})
	creator, err = SegmenterLookup("z")
	test.That(t, err.Error(), test.ShouldContainSubstring, "no Segmenter with name")
	test.That(t, creator, test.ShouldBeNil)
	// duplicate
	test.That(t, func() { RegisterSegmenter(fnName, SegmenterRegistration{fn, utils.JSONTags(params)}) }, test.ShouldPanic)
}
