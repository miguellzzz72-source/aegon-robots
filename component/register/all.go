// Package register registers all components
//
package register

import (

	// register arm.
	_ "go.aegonrobots.com/rdk/component/arm/register"

	// register base.
	_ "go.aegonrobots.com/rdk/component/base/register"

	// register board.
	_ "go.aegonrobots.com/rdk/component/board/register"

	// register camera.
	_ "go.aegonrobots.com/rdk/component/camera/register"

	// register force matrix.
	_ "go.aegonrobots.com/rdk/component/forcematrix/register"

	// register gantry.
	_ "go.aegonrobots.com/rdk/component/gantry/register"

	// register gps.
	_ "go.aegonrobots.com/rdk/component/gps/register"

	// register gripper.
	_ "go.aegonrobots.com/rdk/component/gripper/register"

	// register imu.
	_ "go.aegonrobots.com/rdk/component/imu/register"

	// register input.
	_ "go.aegonrobots.com/rdk/component/input/register"

	// register motor.
	_ "go.aegonrobots.com/rdk/component/motor/register"

	// register sensor.
	_ "go.aegonrobots.com/rdk/component/sensor/register"

	// register servo.
	_ "go.aegonrobots.com/rdk/component/servo/register"
)
