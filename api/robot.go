package api

import (
	"go.aegonrobots.com/robotcore/arm"
	"go.aegonrobots.com/robotcore/board"
	"go.aegonrobots.com/robotcore/gripper"
	"go.aegonrobots.com/robotcore/lidar"
	"go.aegonrobots.com/robotcore/vision"
)

type Robot interface {
	ArmByName(name string) arm.Arm
	GripperByName(name string) gripper.Gripper
	CameraByName(name string) vision.ImageDepthSource
	LidarDeviceByName(name string) lidar.Device
	BoardByName(name string) board.Board
}

type Provider interface {
	Ready(r Robot) error
}
