package tools

import (
	"go.aegonrobots.com/robotcore/artifact"
)

func Clean() error {
	cache, err := artifact.GlobalCache()
	if err != nil {
		return err
	}

	return cache.Clean()
}
