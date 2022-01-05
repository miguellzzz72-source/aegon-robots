// Package register registers all relevant Boards and also subtype specific functions
package register

import (
	"go.aegonrobots.com/rdk/component/board"

	// for boards.
	_ "go.aegonrobots.com/rdk/component/board/arduino"
	_ "go.aegonrobots.com/rdk/component/board/fake"
	_ "go.aegonrobots.com/rdk/component/board/jetson"
	_ "go.aegonrobots.com/rdk/component/board/numato"
	"go.aegonrobots.com/rdk/registry"
)

func init() {
	registry.RegisterResourceSubtype(board.Subtype, registry.ResourceSubtype{
		Reconfigurable: board.WrapWithReconfigurable,
	})
}
