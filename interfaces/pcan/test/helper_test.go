//go:build hardware

// Package test contains the hardware tests. They need a free PCAN-USB adapter on PCAN_USBBUS1 and send messages
// with 500 kBit/s:
//
//	go test -tags hardware ./interfaces/pcan/test
//
// Tests which receive messages are skipped unless the environment variable GOCAN_TEST_NODE is set. They need a second
// node on the bus, which periodically sends these messages with data {1,2,3,4,5,6,7,8}:
//   - 11 bit: 0x123 and 0x321, each every 100 ms
//   - 29 bit: 0x123 and 0x321, each every 100 ms
package test

import (
	"os"
	"testing"

	"github.com/morgadow/gocan"
	"github.com/morgadow/gocan/interfaces/pcan"
)

const (
	testHandle  = pcan.PCAN_USBBUS1
	testChannel = "PCAN_USBBUS1"
)

func requireNode(t *testing.T) {
	t.Helper()
	if os.Getenv("GOCAN_TEST_NODE") == "" {
		t.Skip("needs a second node on the bus, set GOCAN_TEST_NODE if there is one")
	}
}

func requireOK(t *testing.T, name string, status pcan.TPCANStatus, err error) {
	t.Helper()
	if status != pcan.PCAN_ERROR_OK || err != nil {
		t.Fatalf("%s: status 0x%X, err %v", name, uint32(status), err)
	}
}

func requireFree(t *testing.T) {
	t.Helper()
	if err := pcan.LoadAPI(); err != nil {
		t.Fatal(err)
	}
	status, cond, err := pcan.GetParameter(testHandle, pcan.PCAN_CHANNEL_CONDITION)
	requireOK(t, "channel condition", status, err)
	if pcan.TPCANCHannelCondition(cond) != pcan.PCAN_CHANNEL_AVAILABLE {
		t.Fatalf("channel is not free, condition %d", cond)
	}
}

// openChannel opens the channel by the direct driver calls
func openChannel(t *testing.T) {
	t.Helper()
	requireFree(t)
	status, err := pcan.InitializeBasic(testHandle, pcan.PCAN_BAUD_500K)
	requireOK(t, "InitializeBasic", status, err)
	t.Cleanup(func() { _, _ = pcan.Uninitialize(testHandle) })
}

// openBus opens the channel by the bus interface
func openBus(t *testing.T, change func(cfg *gocan.Config)) gocan.Bus {
	t.Helper()
	requireFree(t)
	cfg := gocan.Config{BusType: "pcan", Channel: testChannel, BaudRate: 500000, BusState: gocan.ACTIVE}
	if change != nil {
		change(&cfg)
	}
	bus, err := pcan.NewPCANBus(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bus.Shutdown() })
	return bus
}
