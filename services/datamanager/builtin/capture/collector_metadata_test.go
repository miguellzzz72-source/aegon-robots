package capture

import (
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/arm"
	"go.aegonrobots.com/rdk/data"
	"go.aegonrobots.com/rdk/services/datamanager"
)

func TestCollectorMetadata(t *testing.T) {
	t.Run("newCollectorMetadata()", func(t *testing.T) {
		arm := arm.Named("arm1")
		md := newCollectorMetadata(datamanager.DataCaptureConfig{
			Name:             arm,
			Method:           "JointPositions",
			AdditionalParams: map[string]interface{}{"some": "input"},
		})
		test.That(t, md, test.ShouldResemble, collectorMetadata{
			ResourceName: "arm1",
			MethodParams: "map[some:input]",
			MethodMetadata: data.MethodMetadata{
				API:        arm.API,
				MethodName: "JointPositions",
			},
		})
	})

	t.Run("String()", func(t *testing.T) {
		md := newCollectorMetadata(datamanager.DataCaptureConfig{
			Name:             arm.Named("arm1"),
			Method:           "JointPositions",
			AdditionalParams: map[string]interface{}{"some": "input"},
		})
		exp := "[Resource Name: arm1, API: rdk:component:arm, Method Name: JointPositions, Method Params: map[some:input]]"
		test.That(t, md.String(), test.ShouldResemble, exp)
	})
}
