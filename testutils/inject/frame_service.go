package inject

import (
	"context"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/services/framesystem"
)

// FrameSystemService is an injected FrameSystem service.
type FrameSystemService struct {
	framesystem.Service
	ConfigFunc func(ctx context.Context) ([]*config.FrameSystemPart, error)
}

// Config calls the injected Config or the real version.
func (fss *FrameSystemService) Config(ctx context.Context) ([]*config.FrameSystemPart, error) {
	if fss.ConfigFunc == nil {
		return fss.Config(ctx)
	}
	return fss.ConfigFunc(ctx)
}
