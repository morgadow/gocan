// Package gocan defines a common interface for CAN devices of different manufacturers. Use the package factory to open
// a channel.
package gocan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Errors which are returned by all types of buses. Errors of the driver depend on the manufacturer.
var (
	ErrTimeout    = errors.New("gocan: no message received during timeout")
	ErrClosed     = errors.New("gocan: bus is closed")
	ErrListenOnly = errors.New("gocan: sending is not possible in listen-only mode")
)

// Bus is an open channel. All functions are safe for concurrent use.
type Bus interface {
	// Send queues a message for sending. An error on the bus afterwards, eg. a missing acknowledge, is only visible in
	// State. Returns ErrListenOnly in listen-only mode.
	Send(msg Message) error

	// Recv returns the next message and waits for one if there is none. Returns the error of the context if it is done
	// and ErrClosed if the bus gets closed.
	Recv(ctx context.Context) (Message, error)

	// RecvTimeout returns the next message and waits up to the given duration. Returns ErrTimeout if there was none.
	// Zero does not wait at all, a negative duration waits without a limit.
	RecvTimeout(timeout time.Duration) (Message, error)

	// RecvAll returns all messages of the receive buffer without waiting. Zero as limit returns all of them.
	// If reading fails, the messages read so far are returned together with the error.
	RecvAll(limit int) ([]Message, error)

	// SetFilter only receives messages with an ID in the given range and replaces any previous filter
	SetFilter(from, to uint32, extended bool) error

	// AddFilter expands the filter by another range
	AddFilter(from, to uint32, extended bool) error

	// ResetFilter receives all messages again
	ResetFilter() error

	// State returns the error state of the CAN controller
	State() (BusState, error)

	// Reset clears the receive and transmit buffers
	Reset() error

	// Close disconnects from the channel and releases waiting readers. Does nothing if the bus is closed already.
	Close() error
}

// Tracer is implemented by buses which can record a trace file:
//
//	if tracer, ok := bus.(gocan.Tracer); ok { ... }
type Tracer interface {
	// StartTrace records all messages to a file in the given directory, which has to exist. With maxSizeMB, a new file
	// is started if the size is reached, zero writes a single file.
	StartTrace(dir string, maxSizeMB uint32) error
	StopTrace() error
}

// MessageType is the type of a frame
type MessageType uint8

const (
	DataFrame   MessageType = iota
	RemoteFrame             // requests data from another node
	ErrorFrame              // error on the bus. Only received, the content depends on the manufacturer
	StatusFrame             // change of the bus state. Only received, the content depends on the manufacturer
)

// String returns the name of the constant
func (t MessageType) String() string {
	return enumName("MessageType", int(t), "DataFrame", "RemoteFrame", "ErrorFrame", "StatusFrame")
}

// Message is a CAN or CAN FD message
type Message struct {
	ID   uint32
	Type MessageType
	Data []byte // up to 8 bytes, CAN FD messages can have 12, 16, 20, 24, 32, 48 or 64 bytes too

	// DLC is the data length code. When sending it is only used for remote frames, which request data of this length but
	// do not contain any. For all other messages it is derived from the data.
	DLC uint8

	IsExtended          bool // 29 bit ID instead of 11 bit
	IsFD                bool
	BitRateSwitch       bool // CAN FD only: data is sent with the data bit rate
	ErrorStateIndicator bool // CAN FD only: the sender is error passive

	// only set for received messages
	IsEcho    bool          // message was sent by this bus, see Config.RecvEchoFrames
	Channel   string        // name of the channel as given in the config
	Timestamp time.Duration // time of the device, the start is not defined and depends on the manufacturer
}

// BusState is the error state of a CAN controller
type BusState uint8

const (
	ErrorActive  BusState = iota // no or only a few errors
	ErrorWarning                 // error counters reached a warning limit
	ErrorPassive                 // error counters reached the limit to be error passive
	BusOff                       // disconnected from the bus because of too many errors
)

// String returns the name of the constant
func (s BusState) String() string {
	return enumName("BusState", int(s), "ErrorActive", "ErrorWarning", "ErrorPassive", "BusOff")
}

// ChannelCondition is the availability of a channel
type ChannelCondition uint8

const (
	Available   ChannelCondition = iota
	Occupied                     // in use, depending on the manufacturer a connection might be possible nevertheless
	Unavailable                  // not connected
	Invalid                      // unknown
)

// String returns the name of the constant
func (c ChannelCondition) String() string {
	return enumName("ChannelCondition", int(c), "Available", "Occupied", "Unavailable", "Invalid")
}

func enumName(typeName string, value int, names ...string) string {
	if value < len(names) {
		return names[value]
	}
	return fmt.Sprintf("%s(%d)", typeName, value)
}

// ChannelInfo describes a channel of an attached device
type ChannelInfo struct {
	BusType    string // see Config.BusType
	Channel    string // see Config.Channel
	Name       string // name of the device
	Condition  ChannelCondition
	SupportsFD bool
}

// Config contains the settings of a bus and can be read from a JSON file. Either BaudRate or FD is required.
type Config struct {
	BusType  string    `json:"busType"`      // manufacturer, eg. "pcan"
	Channel  string    `json:"channel"`      // name of the channel, eg. "PCAN_USBBUS1"
	BaudRate uint32    `json:"baudRate"`     // bits per second for classic CAN
	FD       *FDTiming `json:"fd,omitempty"` // opens the channel for CAN FD

	// ListenOnly receives messages without acknowledging them, the bus is not influenced in any way
	ListenOnly bool `json:"listenOnly"`

	RecvStatusFrames bool `json:"recvStatusFrames"`
	RecvRTRFrames    bool `json:"recvRTRFrames"`
	RecvErrorFrames  bool `json:"recvErrorFrames"`
	RecvEchoFrames   bool `json:"recvEchoFrames"` // receive messages sent by this bus
}

// UnmarshalJSON refuses settings of v1 which do not exist anymore. Otherwise a bus which was configured as passive would
// be active on the bus.
func (c *Config) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for name := range fields {
		for removed, replacement := range map[string]string{"busState": "listenOnly", "isFD": "fd", "parameter": "fd"} {
			if strings.EqualFold(name, removed) { // names are not case-sensitive when decoding
				return fmt.Errorf("gocan: config field %q does not exist anymore, use %q", name, replacement)
			}
		}
	}

	type plain Config // without this function
	return json.Unmarshal(data, (*plain)(c))
}

// FDTiming contains the bit timing of a CAN FD bus. All nodes should use the same sample points.
type FDTiming struct {
	Clock   uint32    `json:"clock"`   // clock frequency in Hz, the supported values depend on the device
	Nominal BitTiming `json:"nominal"` // used for everything except of the data of messages with BitRateSwitch
	Data    BitTiming `json:"data"`    // used for the data of messages with BitRateSwitch
}

// BitTiming is the timing of one bit. The resulting bit rate is Clock / (Prescaler * (1 + TSeg1 + TSeg2)).
type BitTiming struct {
	Prescaler uint32 `json:"prescaler"` // clock cycles per time quantum
	TSeg1     uint32 `json:"tseg1"`     // quanta before the sample point, without the synchronisation segment
	TSeg2     uint32 `json:"tseg2"`     // quanta after the sample point
	SJW       uint32 `json:"sjw"`       // synchronisation jump width, at most TSeg2
}
