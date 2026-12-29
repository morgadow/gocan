package pcan

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/morgadow/gocan/v2"
	gopcan "github.com/morgadow/gopcan/v2/pcan"
)

// fakeDriver returns the given values, all other functions panic
type fakeDriver struct {
	driver
	msgs    []gopcan.Message
	err     error
	status  gopcan.Status
	written []gopcan.Message
}

func (f *fakeDriver) Write(msg gopcan.Message) error {
	f.written = append(f.written, msg)
	return f.err
}
func (f *fakeDriver) Read(context.Context) (gopcan.Message, error) { return f.ReadTimeout(0) }
func (f *fakeDriver) ReadTimeout(time.Duration) (gopcan.Message, error) {
	if f.err != nil {
		return gopcan.Message{}, f.err
	}
	return f.msgs[0], nil
}
func (f *fakeDriver) ReadAll(int) ([]gopcan.Message, error) { return f.msgs, f.err }
func (f *fakeDriver) Status() (gopcan.Status, error)        { return f.status, f.err }
func (f *fakeDriver) Close() error                          { return f.err }

var testTiming = gocan.FDTiming{
	Clock:   80_000_000,
	Nominal: gocan.BitTiming{Prescaler: 2, TSeg1: 63, TSeg2: 16, SJW: 16},
	Data:    gocan.BitTiming{Prescaler: 2, TSeg1: 15, TSeg2: 4, SJW: 4},
}

func TestConfig(t *testing.T) {
	for name, tc := range map[string]struct {
		cfg  gocan.Config
		want gopcan.Config
	}{
		"classic":     {gocan.Config{BaudRate: 500000}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_500K}},
		"listen-only": {gocan.Config{BaudRate: 1000000, ListenOnly: true}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_1M, ListenOnly: true}},
		"status":      {gocan.Config{BaudRate: 1000000, RecvStatusFrames: true}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_1M, AllowStatusFrames: true}},
		"error":       {gocan.Config{BaudRate: 1000000, RecvErrorFrames: true}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_1M, AllowErrorFrames: true}},
		"RTR":         {gocan.Config{BaudRate: 1000000, RecvRTRFrames: true}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_1M, AllowRTRFrames: true}},
		"echo":        {gocan.Config{BaudRate: 1000000, RecvEchoFrames: true}, gopcan.Config{Baudrate: gopcan.PCAN_BAUD_1M, AllowEchoFrames: true}},
		"FD": {gocan.Config{FD: &testTiming}, gopcan.Config{BitrateFD: &gopcan.BitrateFD{
			Clock:   80_000_000,
			Nominal: gopcan.BitTiming{Prescaler: 2, TSeg1: 63, TSeg2: 16, SJW: 16},
			Data:    gopcan.BitTiming{Prescaler: 2, TSeg1: 15, TSeg2: 4, SJW: 4},
		}}},
	} {
		tc.cfg.BusType, tc.cfg.Channel = BusType, "PCAN_USBBUS2"
		handle, got, err := toDriverConfig(tc.cfg)
		if err != nil || handle != gopcan.PCAN_USBBUS2 || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, %+v, %v", name, handle, got, err)
		}
	}
}

func TestOpenInvalidConfig(t *testing.T) {
	for name, cfg := range map[string]gocan.Config{
		"bus type":           {BusType: "other", Channel: "PCAN_USBBUS1", BaudRate: 500000},
		"channel":            {Channel: "PCAN_USBBUS0", BaudRate: 500000},
		"no baud rate":       {Channel: "PCAN_USBBUS1"},
		"baud rate":          {Channel: "PCAN_USBBUS1", BaudRate: 1},
		"baud rate and FD":   {Channel: "PCAN_USBBUS1", BaudRate: 500000, FD: &testTiming},
		"invalid FD timings": {Channel: "PCAN_USBBUS1", FD: &gocan.FDTiming{}},
	} {
		if bus, err := Open(cfg); err == nil || bus != nil {
			t.Errorf("%s: got %v, %v", name, bus, err)
		}
	}
}

func TestMessageConversion(t *testing.T) {
	const ext, rtr, fd = gopcan.PCAN_MESSAGE_EXTENDED, gopcan.PCAN_MESSAGE_RTR, gopcan.PCAN_MESSAGE_FD
	for name, tc := range map[string]struct {
		msg      gocan.Message
		raw      gopcan.MessageType
		sendable bool
	}{
		"standard":        {gocan.Message{}, 0, true},
		"extended":        {gocan.Message{IsExtended: true}, ext, true},
		"remote":          {gocan.Message{Type: gocan.RemoteFrame}, rtr, true},
		"extended remote": {gocan.Message{Type: gocan.RemoteFrame, IsExtended: true}, rtr | ext, true},
		"FD":              {gocan.Message{IsFD: true}, fd, true},
		"FD BRS":          {gocan.Message{IsFD: true, BitRateSwitch: true}, fd | gopcan.PCAN_MESSAGE_BRS, true},
		"FD ESI":          {gocan.Message{IsFD: true, ErrorStateIndicator: true}, fd | gopcan.PCAN_MESSAGE_ESI, true},
		"extended echo":   {gocan.Message{IsExtended: true, IsEcho: true}, ext | gopcan.PCAN_MESSAGE_ECHO, false},
		"status":          {gocan.Message{Type: gocan.StatusFrame}, gopcan.PCAN_MESSAGE_STATUS, false},
		"error":           {gocan.Message{Type: gocan.ErrorFrame}, gopcan.PCAN_MESSAGE_ERRFRAME, false},
	} {
		raw := gopcan.Message{ID: 0x123, Type: tc.raw, Data: []byte{1, 2}, DLC: 2, Timestamp: time.Second}
		f := &fakeDriver{msgs: []gopcan.Message{raw}}
		b := &Bus{channel: "PCAN_USBBUS1", driver: f}

		want := tc.msg
		want.ID, want.Data, want.DLC, want.Channel, want.Timestamp = 0x123, []byte{1, 2}, 2, "PCAN_USBBUS1", time.Second
		if got, err := b.RecvTimeout(0); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: received %+v, %v", name, got, err)
		}
		if got, err := b.Recv(t.Context()); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: received %+v, %v with context", name, got, err)
		}

		if !tc.sendable {
			continue
		}
		raw.Timestamp = 0
		if err := b.Send(want); err != nil || !reflect.DeepEqual(f.written, []gopcan.Message{raw}) {
			t.Errorf("%s: sent %+v, %v", name, f.written, err)
		}
	}
}

func TestSendInvalidType(t *testing.T) {
	f := &fakeDriver{}
	for _, msgType := range []gocan.MessageType{gocan.ErrorFrame, gocan.StatusFrame, 99} {
		if err := (&Bus{driver: f}).Send(gocan.Message{Type: msgType}); err == nil || len(f.written) != 0 {
			t.Errorf("%v: got %v, written %v", msgType, err, f.written)
		}
	}
}

func TestErrors(t *testing.T) {
	busOff := &gopcan.Error{Op: "CAN_Read", Status: gopcan.PCAN_ERROR_BUSOFF}
	for _, tc := range []struct{ err, want error }{
		{gopcan.ErrTimeout, gocan.ErrTimeout},
		{gopcan.ErrClosed, gocan.ErrClosed},
		{gopcan.ErrListenOnly, gocan.ErrListenOnly},
		{context.Canceled, context.Canceled},
		{busOff, gopcan.PCAN_ERROR_BUSOFF},
	} {
		b := &Bus{driver: &fakeDriver{err: tc.err, msgs: []gopcan.Message{{ID: 1}}}}
		_, recvErr := b.RecvTimeout(0)
		msgs, allErr := b.RecvAll(0)
		_, stateErr := b.State()
		for name, err := range map[string]error{
			"Send": b.Send(gocan.Message{}), "RecvTimeout": recvErr, "RecvAll": allErr, "State": stateErr, "Close": b.Close(),
		} {
			if !errors.Is(err, tc.want) {
				t.Errorf("%s: got %v, want %v", name, err, tc.want)
			}
		}
		if len(msgs) != 1 || msgs[0].ID != 1 {
			t.Errorf("messages before the error are lost, got %v", msgs)
		}
	}
}

func TestState(t *testing.T) {
	for status, want := range map[gopcan.Status]gocan.BusState{
		gopcan.PCAN_ERROR_OK:                                   gocan.ErrorActive,
		gopcan.PCAN_ERROR_QRCVEMPTY:                            gocan.ErrorActive,
		gopcan.PCAN_ERROR_BUSLIGHT:                             gocan.ErrorWarning,
		gopcan.PCAN_ERROR_BUSHEAVY | gopcan.PCAN_ERROR_XMTFULL: gocan.ErrorWarning,
		gopcan.PCAN_ERROR_BUSPASSIVE:                           gocan.ErrorPassive,
		gopcan.PCAN_ERROR_ANYBUSERR:                            gocan.BusOff,
	} {
		if got, err := (&Bus{driver: &fakeDriver{status: status}}).State(); err != nil || got != want {
			t.Errorf("status 0x%X: got %v, %v", uint32(status), got, err)
		}
	}
	if _, err := (&Bus{driver: &fakeDriver{status: gopcan.PCAN_ERROR_ILLDATA}}).State(); !errors.Is(err, gopcan.PCAN_ERROR_ILLDATA) {
		t.Errorf("got %v", err)
	}
}

func TestChannelInfo(t *testing.T) {
	for condition, want := range map[gopcan.ChannelCondition]gocan.ChannelCondition{
		gopcan.PCAN_CHANNEL_UNAVAILABLE: gocan.Unavailable,
		gopcan.PCAN_CHANNEL_AVAILABLE:   gocan.Available,
		gopcan.PCAN_CHANNEL_OCCUPIED:    gocan.Occupied,
		gopcan.PCAN_CHANNEL_PCANVIEW:    gocan.Occupied,
		99:                              gocan.Invalid,
	} {
		got := toChannelInfo(gopcan.ChannelInfo{Handle: gopcan.PCAN_USBBUS9, Name: "PCAN-USB", Condition: condition})
		if got != (gocan.ChannelInfo{BusType: "pcan", Channel: "PCAN_USBBUS9", Name: "PCAN-USB", Condition: want}) {
			t.Errorf("got %+v", got)
		}
	}
	if !toChannelInfo(gopcan.ChannelInfo{Features: gopcan.FEATURE_FD_CAPABLE}).SupportsFD {
		t.Error("CAN FD support is not reported")
	}
}
