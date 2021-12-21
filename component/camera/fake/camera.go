package fake

import (
	"context"
	"image"
	"image/color"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/component/camera"
	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/pointcloud"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/rimage"
	"go.aegonrobots.com/core/robot"
)

func init() {
	registry.RegisterComponent(
		camera.Subtype,
		"fake",
		registry.Component{Constructor: func(
			ctx context.Context,
			r robot.Robot,
			config config.Component,
			logger golog.Logger,
		) (interface{}, error) {
			return &Camera{Name: config.Name}, nil
		}})
}

// Camera is a fake camera that always returns the same image.
type Camera struct {
	Name string
}

// Next always returns the same image with a red dot in the center.
func (c *Camera) Next(ctx context.Context) (image.Image, func(), error) {
	img := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
	img.Set(16, 16, rimage.Red)
	return img, func() {}, nil
}

// NextPointCloud always returns a pointcloud with a single pixel
func (c *Camera) NextPointCloud(ctx context.Context) (pointcloud.PointCloud, error) {
	pc := pointcloud.New()
	return pc, pc.Set(pointcloud.NewColoredPoint(16, 16, 16, color.NRGBA{255, 0, 0, 255}))
}

// Close does nothing.
func (c *Camera) Close() error {
	return nil
}
