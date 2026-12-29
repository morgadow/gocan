# gocan

A Golang CAN Bus interface supporting different CAN device manufactures.

> Note: This package currently only supports windows. It can be built for other platforms, but connecting returns an
> error there. Any help porting this to other platforms is welcome!

```
go get github.com/morgadow/gocan/factory
```

When updating from v1.2.0 or older, run `go mod tidy` afterwards to add the new dependency on gopcan.

All devices are used by the same interface:

```golang
// Interface for all main CANBus functionality. Lower device interfaces may support more functionality
type Bus interface {
	Send(*Message) error                                          // Send a single message on the CAN bus
	Recv(timeout int) (*Message, error)                           // Receive single message from CAN bus with timeout in [ms], a timeout below zero is treated as no timeout
	StatusIsOkay() (bool, error)                                  // Check function if the connection state is okay
	Status() (uint32, error)                                      // Returns the CAN status code, which can differ between different devices
	State() BusState                                              // Returns the bus state (ACTIVE or PASSIVE)
	ReadBuffer(limit uint16) ([]Message, error)                   // Empties the internal CAN hardware message buffer is device supports this feature with a maximum message count
	SetFilter(fromID MessageID, toID MessageID, mode uint8) error // Set a message id filter on hardware if supported by device
	ResetFilter() error                                           // Removes set message filter
	Reset() error                                                 // Reset rx and tx buffer, does not reset hardware
	Shutdown() error                                              // Disconnect from device
	ChannelCondition() (ChannelCondition, error)                  // Returns channel condition
	TraceStart(filePath string, maxFileSize uint32) error         // Starts recording a trace on given path with a max file size in MB (0 for unlimited file size). Note: For most hardware, to fill the trace file, the Recv() function must be called!
	TraceStop() error                                             // Stops recording currently running trace
}
```

## Interfaces

### PEAK Systems

Bus type `pcan`, needs an installed PCAN driver. The driver is accessed by [gopcan](https://github.com/morgadow/gopcan),
which can also be used on its own if only PCAN devices are needed.

This is the example from [examples/main.go](examples/main.go):

```golang
package main

import (
	"fmt"
	"log"

	"github.com/morgadow/gocan"
	"github.com/morgadow/gocan/factory"
	"github.com/morgadow/gocan/interfaces/pcan"
)

func main() {

	// list all available channels
	for busType, channels := range factory.ListAllChannels() {
		fmt.Printf("Available channels for bustype '%v': %v\n", busType, channels)
	}

	// connect to new channel
	cfg := gocan.Config{BusType: "pcan", Channel: "PCAN_USBBUS1", BaudRate: 500000, BusState: gocan.ACTIVE}
	canbus, err := factory.CreateBus(&cfg)
	if err != nil {
		log.Fatalf("Error creating can connection: %v", err)
	}
	defer canbus.Shutdown()

	// send a standard message
	err = canbus.Send(&gocan.Message{ID: 0x123, Data: []byte{1, 2, 3, 4, 5, 6, 7, 8}})
	if err != nil {
		fmt.Printf("Error sending message: %v\n", err)
	}

	// send an extended message
	err = canbus.Send(&gocan.Message{ID: 0x12345, Data: []byte{0x55, 0x55}, IsExtended: true})
	if err != nil {
		fmt.Printf("Error sending message: %v\n", err)
	}

	// only receive extended messages with an ID from 0x100 to 0x200
	err = canbus.SetFilter(0x100, 0x200, uint8(pcan.PCAN_MODE_EXTENDED))
	if err != nil {
		fmt.Printf("Error setting filter: %v\n", err)
	}

	// read a message with timeout (only receives one if another device is sending)
	msg, err := canbus.Recv(500)
	switch {
	case err != nil:
		fmt.Printf("Error reading message: %v\n", err)
	case msg != nil:
		fmt.Printf("Received message with ID 0x%X and data %v at %v µs\n", uint32(msg.ID), msg.Data, msg.TimeStampMicros)
	default:
		fmt.Println("Did not receive a message during timeout of 500 ms")
	}

	// check the state of the bus, eg. if nobody acknowledges the sent messages
	ok, err := canbus.StatusIsOkay()
	fmt.Printf("Bus okay: %v, error: %v\n", ok, err)
}
```

Some notes on receiving messages:

- `Recv` returns neither a message nor an error if there was no message during the timeout.
- `Recv` returns an error if reading is not possible, eg. after `Shutdown` or in bus-off state. Warnings of the error
  counters are no reading errors, use `Status` or `StatusIsOkay` to check for them.
- `Message.TimeStamp` contains full seconds, use `Message.TimeStampMicros` for a higher resolution.

## Tests

- `go test ./...` runs the unit tests, which need neither hardware nor the driver.
- `go test -tags hardware ./interfaces/pcan/test` runs the tests with a PCAN-USB adapter on `PCAN_USBBUS1`. See
  [helper_test.go](interfaces/pcan/test/helper_test.go) for the tests which need a second node on the bus.

## Changelog

- v1.0.0:
  - initial working version implementing project structure for sending and receiving messages over a CAN bus connection
  - fully implemented *pcan* can interface

- v1.0.1:
  - message DLC now automatically evaluated when sending a message, before this the DLC must be set manually to an non zero value
  - updated README with an changelog section

- v1.1.0:
  - internal restructure for PCAN interface
  - added tracing related functions to gocan bus interface and implemented functionality in PCAN interface
    - added TraceStart(filePath string, maxFileSize int) error:
    - added TraceStop() error
  - changed license from MIT to GPLv3
  - added factory function for detecting available handles
  - changed config struct for more receive filtering options and implemented direct dll support for this settings in PCAN
  - changed internal call convention for PCAN driver
  - changed pcan handle initialization to be only for plug n play devices on gocan interface, old variant still usable for direct pcan interface call

- v1.1.1:
  - bugfix in pcan interface error handling where nil errors are tried to convert into syscall errors

- v1.1.2:
  - Updated trace handling for PCAN interface. MaxFileSize is now uint32 not int

- v1.1.3:
  - Introduced more specific PCAN parameter types
  - Improved function to retrieve available PCAN channels
  - Fixed a bug where available pcan channels would not ne displayed
  - Added interval timing test and added more unit-tests

- v1.1.4:
  - Updated documentation

- v1.2.0:
  - Updated go version from go1.16 to go1.23
  - Updated internal PCAN interface error handling to be cleaner
  - Added warnings on incompatible but working PCAN API calls
  - Updated test functions
  - Updated readme with compatibility hint

- v1.2.1:
  - PCAN driver access is now provided by [gopcan](https://github.com/morgadow/gopcan), names and signatures in `interfaces/pcan` are unchanged
  - Fixed list of available channels being empty although an adapter is connected
  - Fixed `FILE_NOT_FOUND` and other false errors, eg. in `Shutdown`
  - Fixed `SetFilter` blocking all messages, the range is validated now
  - Fixed `LookUpChannel` and `AttachedChannels_Extended`
  - Fixed trace paths with special characters like umlauts, the directory has to exist
  - Package can be built on all platforms, the PCAN driver is only supported on windows

- v1.2.2:
  - **Changed behavior:** `Recv` returns an error if reading fails, eg. after `Shutdown` or in bus-off state. Before, it returned an empty message with ID 0 without an error or never returned
  - Fixed `ReadBuffer` running endlessly if reading fails, it returns the messages read so far and an error
  - Fixed `Recv` exceeding its timeout
  - Bus warnings reported together with a message or by the error counters are no reading errors, use `Status` to check for them

- v1.2.3:
  - Fixed message type of received messages: extended remote frames and echo frames were reported as standard data frames
  - Added `Message.TimeStampMicros` as `Message.TimeStamp` only contains full seconds, and `Message.IsEcho`
  - Fixed crash on received messages with a DLC above 8

- v1.2.4:
  - **Changed behavior:** `Send` returns an error for messages which can not be sent as given: more than 8 data bytes, too large IDs, invalid types or FD messages
  - **Changed behavior:** `Send` returns `ErrListenOnly` if the bus state is PASSIVE, the message was silently dropped before
  - **Changed behavior:** `NewPCANBus` returns an error if a setting of the config can not be applied
  - `Send` supports remote frames, `Message.DLC` is the requested length
  - Listen-only mode is activated before connecting, so a PASSIVE bus is never active
  - Fixed frames being received although they are deactivated in the config, eg. the initial status frame
  - `Shutdown` can be called multiple times
  - Fixed `ChannelCondition` of channels used by PCAN-View, they are occupied

- v1.2.5:
  - Reworked hardware tests, they are only executed with the build tag `hardware`
  - Updated example and documentation
  - Added CI

## Known Issues

This section lists all known-issues, missing features and open bugs.

### Interfaces

#### PCAN

- CAN FD is not implemented
- Linux and macOS are not supported
- Only ranges of message IDs can be filtered, message masks are not supported
- Receiving messages from a second node, including the message filter, is not tested with the current version yet
