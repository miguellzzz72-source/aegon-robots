package tools

import "go.aegonrobots.com/robotcore/artifact"

func Import() error {
	cache, err := artifact.GlobalCache()
	if err != nil {
		return err
	}

	_, err = cache.Ensure("/")
	return err
}
