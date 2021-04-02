package api

import (
	"context"

	"go.aegonrobots.com/robotcore/board"
	"go.aegonrobots.com/robotcore/lidar"
	pb "go.aegonrobots.com/robotcore/proto/api/v1"
	"go.aegonrobots.com/robotcore/sensor"

	"github.com/edaniels/golog"
	"github.com/edaniels/gostream"
)

type Robot interface {
	// providers are for singletons for a whole model
	ProviderByModel(model string) Provider
	AddProvider(p Provider, c Component)

	RemoteByName(name string) Robot
	ArmByName(name string) Arm
	BaseByName(name string) Base
	GripperByName(name string) Gripper
	CameraByName(name string) gostream.ImageSource
	LidarDeviceByName(name string) lidar.Device
	BoardByName(name string) board.Board
	SensorByName(name string) sensor.Device

	RemoteNames() []string
	ArmNames() []string
	GripperNames() []string
	CameraNames() []string
	LidarDeviceNames() []string
	BaseNames() []string
	BoardNames() []string
	SensorNames() []string

	// this is allowed to be partial or empty
	GetConfig(ctx context.Context) (Config, error)

	// use CreateStatus helper in most cases
	Status(ctx context.Context) (*pb.Status, error)

	Logger() golog.Logger
	Close(ctx context.Context) error
}

type Provider interface {
	Ready(r Robot) error
}
