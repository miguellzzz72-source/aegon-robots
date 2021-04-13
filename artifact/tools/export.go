package tools

import (
	"go.aegonrobots.com/robotcore/artifact"
)

func Export() error {
	cache, err := artifact.GlobalCache()
	if err != nil {
		return err
	}

	return cache.WriteThroughUser()
}
