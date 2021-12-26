// Package register registers all relevant Boards and also subtype specific functions
package register

import (
	"go.aegonrobots.com/rdk/component/board"

	// for board.
	_ "go.aegonrobots.com/rdk/component/board/arduino"

	// for board.
	_ "go.aegonrobots.com/rdk/component/board/fake"

	// for board.
	_ "go.aegonrobots.com/rdk/component/board/jetson"

	// for board.
	_ "go.aegonrobots.com/rdk/component/board/numato"

	// _ "go.aegonrobots.com/rdk/component/board/pi"      // for board.
	"go.aegonrobots.com/rdk/registry"
)

func init() {
	registry.RegisterResourceSubtype(board.Subtype, registry.ResourceSubtype{
		Reconfigurable: board.WrapWithReconfigurable,
	})
}
