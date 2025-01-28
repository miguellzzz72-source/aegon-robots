package ffmpeg

import (
	"context"
	"os"
	"testing"

	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils/artifact"

	"go.aegonrobots.com/rdk/components/camera"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/utils"
)

func TestFFMPEGCamera(t *testing.T) {
	logger := logging.NewTestLogger(t)
	ctx := context.Background()
	path := artifact.MustPath("components/camera/ffmpeg/testsrc.mpg")
	cam, err := NewFFMPEGCamera(ctx, &Config{VideoPath: path}, logger)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, err, test.ShouldBeNil)
	for i := 0; i < 5; i++ {
		_, err = camera.DecodeImageFromCamera(ctx, utils.MimeTypeJPEG, nil, cam)
		test.That(t, err, test.ShouldBeNil)
	}
	test.That(t, cam.Close(context.Background()), test.ShouldBeNil)
}

func TestFFMPEGNotFound(t *testing.T) {
	oldpath := os.Getenv("PATH")
	defer func() {
		os.Setenv("PATH", oldpath)
	}()
	os.Unsetenv("PATH")
	_, err := NewFFMPEGCamera(context.Background(), nil, nil)
	test.That(t, err.Error(), test.ShouldContainSubstring, "not found")
}
