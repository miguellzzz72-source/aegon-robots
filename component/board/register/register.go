// Package register registers all relevant Boards and also subtype specific functions
package register

import (
	"go.aegonrobots.com/core/component/board"

	_ "go.aegonrobots.com/core/component/board/arduino" // for board
	_ "go.aegonrobots.com/core/component/board/fake"    // for board
	_ "go.aegonrobots.com/core/component/board/jetson"  // for board
	_ "go.aegonrobots.com/core/component/board/numato"  // for board

	// TODO(https://github.com/aegonrobotics/core/issues/377): build constraints exclude
	// all go files, so this cannot simply be imported here
	// _ "go.aegonrobots.com/core/component/board/pi"      // for board

	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"
)

func init() {
	registry.RegisterResourceSubtype(board.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return board.WrapWithReconfigurable(r)
		},
	})
}
