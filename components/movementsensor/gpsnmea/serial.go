// Package gpsnmea implements an NMEA gps.
package gpsnmea

import (
	"context"

	"go.aegonrobots.com/rdk/components/movementsensor"
	"go.aegonrobots.com/rdk/components/movementsensor/gpsutils"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
)

// NewSerialGPSNMEA creates a component that communicates over a serial port.
func NewSerialGPSNMEA(ctx context.Context, name resource.Name, conf *Config, logger logging.Logger) (movementsensor.MovementSensor, error) {
	dev, err := gpsutils.NewSerialDataReader(ctx, conf.SerialConfig, logger)
	if err != nil {
		return nil, err
	}

	return newNMEAMovementSensor(ctx, name, dev, logger)
}
