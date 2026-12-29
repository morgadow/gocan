package factory

import (
	"testing"

	"github.com/morgadow/gocan/v2"
)

func TestOpenInvalidConfig(t *testing.T) {
	for _, cfg := range []gocan.Config{{}, {BusType: "other"}, {BusType: "pcan"}} {
		if bus, err := Open(cfg); err == nil || bus != nil { // must not be a nil pointer in an interface
			t.Errorf("%+v: got %v, %v", cfg, bus, err)
		}
	}
}
