// Package factory opens and lists the channels of all supported manufacturers.
package factory

import (
	"fmt"

	"github.com/morgadow/gocan/v2"
	"github.com/morgadow/gocan/v2/interfaces/pcan"
)

// Open connects to the channel selected by Config.BusType and Config.Channel
func Open(cfg gocan.Config) (gocan.Bus, error) {
	switch cfg.BusType {
	case pcan.BusType:
		bus, err := pcan.Open(cfg)
		if err != nil {
			return nil, err // do not return a nil pointer as interface
		}
		return bus, nil
	}
	return nil, fmt.Errorf("gocan: invalid bus type %q", cfg.BusType)
}

// Channels returns the channels of all supported manufacturers, including channels which are in use or not available.
// Returns an error if a driver is not installed.
func Channels() ([]gocan.ChannelInfo, error) {
	return pcan.Channels()
}
