package camera_test

import (
	"context"
	"image"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/camera"
	"go.aegonrobots.com/rdk/rimage"
	camerautils "go.aegonrobots.com/rdk/robot/web/stream/camera"
	"go.aegonrobots.com/rdk/testutils/inject"
	"go.aegonrobots.com/rdk/utils"
)

func TestVideoSourceFromCamera(t *testing.T) {
	sourceImg := image.NewRGBA(image.Rect(0, 0, 3, 3))
	cam := &inject.Camera{
		ImageFunc: func(ctx context.Context, mimeType string, extra map[string]interface{}) ([]byte, camera.ImageMetadata, error) {
			imgBytes, err := rimage.EncodeImage(ctx, sourceImg, utils.MimeTypePNG)
			test.That(t, err, test.ShouldBeNil)
			return imgBytes, camera.ImageMetadata{MimeType: utils.MimeTypePNG}, nil
		},
	}
	vs := camerautils.VideoSourceFromCamera(context.Background(), cam)

	stream, err := vs.Stream(context.Background())
	test.That(t, err, test.ShouldBeNil)

	img, _, err := stream.Next(context.Background())
	test.That(t, err, test.ShouldBeNil)

	diffVal, _, err := rimage.CompareImages(img, sourceImg)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, diffVal, test.ShouldEqual, 0)
}
