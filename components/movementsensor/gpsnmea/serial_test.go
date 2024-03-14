package gpsnmea

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/movementsensor"
	"go.aegonrobots.com/rdk/components/movementsensor/gpsutils"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
	rutils "go.aegonrobots.com/rdk/utils"
)

func TestNewSerialMovementSensor(t *testing.T) {
	var deps resource.Dependencies
	path := "somepath"

	cfig := resource.Config{
		Name:  "movementsensor1",
		Model: resource.DefaultModelFamily.WithModel("gps-nmea"),
		API:   movementsensor.API,
		Attributes: rutils.AttributeMap{
			"path":            "",
			"correction_path": "",
		},
	}

	logger := logging.NewTestLogger(t)
	ctx := context.Background()

	g, err := newNMEAGPS(ctx, deps, cfig, logger)
	test.That(t, g, test.ShouldBeNil)
	test.That(t, err, test.ShouldNotBeNil)

	cfig = resource.Config{
		Name:  "movementsensor1",
		Model: resource.DefaultModelFamily.WithModel("gps-nmea"),
		API:   movementsensor.API,
		ConvertedAttributes: &Config{
			ConnectionType: "serial",
			SerialConfig: &gpsutils.SerialConfig{
				SerialPath:     path,
				SerialBaudRate: 0,
			},
		},
	}
	g, err = newNMEAGPS(ctx, deps, cfig, logger)
	passErr := "open " + path + ": no such file or directory"
	if err == nil || err.Error() != passErr {
		test.That(t, err, test.ShouldBeNil)
		test.That(t, g, test.ShouldNotBeNil)
	}
}

func TestCloseSerial(t *testing.T) {
	logger := logging.NewTestLogger(t)
	ctx := context.Background()
	g := &NMEAMovementSensor{
		logger: logger,
	}

	err := g.Close(ctx)
	test.That(t, err, test.ShouldBeNil)
}
