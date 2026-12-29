# gocan

A Golang CAN Bus interface supporting different CAN device manufactures.

> Note: This package currently only supports windows. It can be built for other platforms, but connecting returns an
> error there. Any help porting this to other platforms is welcome!

## Usage

```
go get github.com/morgadow/gocan/v2/factory
```

This is the example from [examples/main.go](examples/main.go):

```golang
package main

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/morgadow/gocan/v2"
	"github.com/morgadow/gocan/v2/factory"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// list all channels
	channels, err := factory.Channels()
	if err != nil {
		return err
	}
	for _, channel := range channels {
		fmt.Printf("Found %s channel %s (%s): %v\n", channel.BusType, channel.Channel, channel.Name, channel.Condition)
	}

	// connect to channel
	bus, err := factory.Open(gocan.Config{BusType: "pcan", Channel: "PCAN_USBBUS1", BaudRate: 500000})
	if err != nil {
		return err
	}
	defer bus.Close()

	// only receive standard messages from 0x100 to 0x200 and the extended message 0x12345
	if err := bus.SetFilter(0x100, 0x200, false); err != nil {
		return err
	}
	if err := bus.AddFilter(0x12345, 0x12345, true); err != nil {
		return err
	}

	// send a standard and an extended message
	if err := bus.Send(gocan.Message{ID: 0x123, Data: []byte{1, 2, 3, 4, 5, 6, 7, 8}}); err != nil {
		return err
	}
	if err := bus.Send(gocan.Message{ID: 0x12345, IsExtended: true, Data: []byte{0x55, 0x55}}); err != nil {
		return err
	}

	// receive a message with a timeout of 500 ms, use bus.Recv to wait with a context
	msg, err := bus.RecvTimeout(500 * time.Millisecond)
	switch {
	case err == nil:
		fmt.Printf("Received message 0x%X with data %v at %v\n", msg.ID, msg.Data, msg.Timestamp)
	case errors.Is(err, gocan.ErrTimeout):
		fmt.Println("Did not receive a message in timeout of 500 ms")
	default:
		return err
	}

	// check the state of the bus, eg. if nobody acknowledges the sent messages
	state, err := bus.State()
	if err != nil {
		return err
	}
	fmt.Println("Bus state:", state)
	return nil
}
```

All devices are used by the interface `gocan.Bus`, see [gocan.go](gocan.go) for the description of its functions:

```golang
type Bus interface {
	Send(msg Message) error
	Recv(ctx context.Context) (Message, error)
	RecvTimeout(timeout time.Duration) (Message, error)
	RecvAll(limit int) ([]Message, error)
	SetFilter(from, to uint32, extended bool) error
	AddFilter(from, to uint32, extended bool) error
	ResetFilter() error
	State() (BusState, error)
	Reset() error
	Close() error
}
```

- `RecvTimeout` returns `gocan.ErrTimeout` if there was no message.
- `Close` releases all waiting readers, which return `gocan.ErrClosed`.
- Warnings of the error counters and a missing acknowledge are no errors when receiving or sending, use `State` to check
  for them.
- Buses which can record a trace file also implement `gocan.Tracer`.

### Config

`gocan.Config` can be read from a JSON file. Status, RTR, error and echo frames are only received if they are activated.

```json
{
  "busType": "pcan",
  "channel": "PCAN_USBBUS1",
  "baudRate": 500000,
  "listenOnly": false,
  "recvStatusFrames": false,
  "recvRTRFrames": false,
  "recvErrorFrames": false,
  "recvEchoFrames": false
}
```

### CAN FD (experimental)

CAN FD is implemented, but **not tested with hardware yet**. It is activated by `fd` instead of `baudRate`. This is the
timing for 500 kBit/s and 2 MBit/s:

```json
{
  "busType": "pcan",
  "channel": "PCAN_USBBUS1",
  "fd": {
    "clock": 80000000,
    "nominal": {"prescaler": 2, "tseg1": 63, "tseg2": 16, "sjw": 16},
    "data": {"prescaler": 2, "tseg1": 15, "tseg2": 4, "sjw": 4}
  }
}
```

```golang
err := bus.Send(gocan.Message{ID: 0x123, IsFD: true, BitRateSwitch: true, Data: make([]byte, 64)})
```

Classic messages can be sent on a CAN FD bus too.

## Interfaces

### PEAK Systems

Bus type `pcan`, needs an installed PCAN driver. The driver is accessed by [gopcan](https://github.com/morgadow/gopcan),
which can also be used on its own if only PCAN devices are needed. Its functions and errors are available too:

```golang
import (
	"github.com/morgadow/gocan/v2/interfaces/pcan"
	gopcan "github.com/morgadow/gopcan/v2/pcan"
)

if pcanBus, ok := bus.(*pcan.Bus); ok {
	err := pcanBus.Driver().SetLED(true)
}
if errors.Is(err, gopcan.PCAN_ERROR_BUSOFF) {
	// ...
}
```

## Migration from v1

v1 is not maintained anymore.

| v1 | v2 |
|---|---|
| `github.com/morgadow/gocan` | `github.com/morgadow/gocan/v2` |
| `factory.CreateBus(&cfg)` | `factory.Open(cfg)` |
| `factory.ListAllChannels()` | `factory.Channels()`, returns an error if the driver is missing |
| `Recv(ms)`, returns `nil, nil` on timeout | `RecvTimeout(duration)`, returns `ErrTimeout`, or `Recv(ctx)` |
| `ReadBuffer` | `RecvAll` |
| `SetFilter(from, to, uint8(pcan.PCAN_MODE_EXTENDED))` | `SetFilter(from, to, true)` |
| `StatusIsOkay`, `Status` | `State`, returns the error state of the controller |
| `State` | `Config.ListenOnly` |
| `Shutdown` | `Close` |
| `TraceStart`, `TraceStop` | `StartTrace` and `StopTrace` of `gocan.Tracer` |
| `Bus.ChannelCondition` | `Condition` of `factory.Channels` |
| `Config.BusState: gocan.PASSIVE` | `Config.ListenOnly: true` |
| `Config.IsFD`, `Config.FDParameter` | `Config.FD` |
| `Message.TimeStamp`, `Message.TimeStampMicros` | `Message.Timestamp` as `time.Duration` |
| `FDBitRateSwitchFrame`, `FDErrorStateIndicator` | `Message.BitRateSwitch`, `Message.ErrorStateIndicator` |
| Functions and constants of the driver in `interfaces/pcan` | use [gopcan](https://github.com/morgadow/gopcan) |

Changed behavior:

- Changes of the bus state are received as `StatusFrame` instead of `ErrorFrame`.
- JSON files with the removed fields `BusState`, `isFD` or `Parameter` are refused, as a passive bus would be active
  otherwise. All other files can still be used.

## Tests

- `go test ./...` runs the unit tests, which need neither hardware nor the driver.
- `go test -tags hardware ./interfaces/pcan` additionally uses the PCAN-USB adapter on `PCAN_USBBUS1` and sends messages
  with 500 kBit/s.
- With the environment variable `GOCAN_TEST_PEER`, eg. `PCAN_USBBUS2`, messages are transferred between both channels.
  They have to be connected to the same terminated bus without other nodes. CAN FD messages are transferred if both of
  them support CAN FD.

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

- v2.0.0:
  - New API, see [Migration from v1](#migration-from-v1). v1 is not maintained anymore
  - Added `Recv` with context, `AddFilter`, status frames and errors which are common for all manufacturers
  - `State` returns the error state of the CAN controller
  - Added CAN FD (experimental, not tested with hardware yet)
  - Functions of the PCAN driver are only provided by gopcan
  - Requires Go 1.26

## Known Issues

This section lists all known-issues, missing features and open bugs.

### Interfaces

#### PCAN

- CAN FD is not tested with hardware yet
- Linux and macOS are not supported
- Only ranges of message IDs can be filtered, message masks are not supported
- Receiving messages from a second node, including the message filter, is not tested with hardware yet
