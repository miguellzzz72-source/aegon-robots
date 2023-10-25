package rtkutils

import (
	"context"
	"strings"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/logging"
)

func TestGPSModels(t *testing.T) {
	logger := logging.NewTestLogger(t)
	ctx := context.Background()

	t.Run("rover", func(t *testing.T) {
		cfg1 := `{
		"disable_partial_start": true,
		"components": [
			{
				"model": "gps-rtk",
				"name": "rover",
				"type": "movement_sensor",
				"attributes": {
					"correction_source": "something"
				}
			}
					]
		}`
		_, err := config.FromReader(ctx, "", strings.NewReader(cfg1), logger)
		test.That(t, err, test.ShouldBeNil)
	})
}
