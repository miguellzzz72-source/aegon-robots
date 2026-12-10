// Package register registers the state machine service and its implementations.
package register

import (
	// register state machine.
	_ "go.aegonrobots.com/rdk/services/statemachine"
	_ "go.aegonrobots.com/rdk/services/statemachine/builtin"
)
