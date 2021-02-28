package api

import (
	"github.com/edaniels/gostream"

	"go.aegonrobots.com/robotcore/arm"
	"go.aegonrobots.com/robotcore/board"
	"go.aegonrobots.com/robotcore/gripper"
	"go.aegonrobots.com/robotcore/lidar"
)

type Robot interface {
	ArmByName(name string) arm.Arm
	GripperByName(name string) gripper.Gripper
	CameraByName(name string) gostream.ImageSource
	LidarDeviceByName(name string) lidar.Device
	BoardByName(name string) board.Board
}

type Provider interface {
	Ready(r Robot) error
}
