// Package pcan implements gocan.Bus for the CAN hardware of PEAK-System by using gopcan.
package pcan

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/morgadow/gocan/v2"
	gopcan "github.com/morgadow/gopcan/v2/pcan"
)

// BusType is the value of gocan.Config.BusType for this package
const BusType = "pcan"

// driver contains the used functions of gopcan.Bus, which is replaced in unit tests
type driver interface {
	Write(msg gopcan.Message) error
	Read(ctx context.Context) (gopcan.Message, error)
	ReadTimeout(timeout time.Duration) (gopcan.Message, error)
	ReadAll(limit int) ([]gopcan.Message, error)
	SetFilter(from, to uint32, extended bool) error
	AddFilter(from, to uint32, extended bool) error
	ResetFilter() error
	Status() (gopcan.Status, error)
	Reset() error
	StartTrace(dir string, maxSizeMB uint32) error
	StopTrace() error
	Close() error
}

// Bus is an open PCAN channel. It implements gocan.Bus and gocan.Tracer.
type Bus struct {
	channel string
	driver  driver
}

var (
	_ gocan.Bus    = (*Bus)(nil)
	_ gocan.Tracer = (*Bus)(nil)
)

// Open connects to a channel. CAN FD is experimental, as it is not tested with hardware yet.
func Open(cfg gocan.Config) (*Bus, error) {
	handle, driverCfg, err := toDriverConfig(cfg)
	if err != nil {
		return nil, err
	}
	bus, err := gopcan.Open(handle, driverCfg)
	if err != nil {
		return nil, toError(err)
	}
	return &Bus{channel: cfg.Channel, driver: bus}, nil
}

func toDriverConfig(cfg gocan.Config) (gopcan.Handle, gopcan.Config, error) {
	result := gopcan.Config{
		ListenOnly:        cfg.ListenOnly,
		AllowStatusFrames: cfg.RecvStatusFrames,
		AllowErrorFrames:  cfg.RecvErrorFrames,
		AllowRTRFrames:    cfg.RecvRTRFrames,
		AllowEchoFrames:   cfg.RecvEchoFrames,
	}
	if cfg.BusType != "" && cfg.BusType != BusType {
		return 0, result, fmt.Errorf("gocan: invalid bus type %q for a PCAN channel", cfg.BusType)
	}
	handle, err := gopcan.ParseHandle(cfg.Channel)
	if err != nil {
		return 0, result, err
	}
	if (cfg.BaudRate == 0) == (cfg.FD == nil) {
		return 0, result, errors.New("gocan: either BaudRate or FD has to be set")
	}
	if cfg.FD != nil {
		result.BitrateFD = &gopcan.BitrateFD{
			Clock:   cfg.FD.Clock,
			Nominal: gopcan.BitTiming(cfg.FD.Nominal),
			Data:    gopcan.BitTiming(cfg.FD.Data),
		}
		return handle, result, nil
	}
	result.Baudrate, err = gopcan.ParseBaudrate(cfg.BaudRate)
	return handle, result, err
}

// Channels returns all channels known by the driver
func Channels() ([]gocan.ChannelInfo, error) {
	infos, err := gopcan.Channels()
	if err != nil {
		return nil, err
	}
	result := make([]gocan.ChannelInfo, len(infos))
	for i, info := range infos {
		result[i] = toChannelInfo(info)
	}
	return result, nil
}

func toChannelInfo(info gopcan.ChannelInfo) gocan.ChannelInfo {
	condition := gocan.Invalid
	switch info.Condition {
	case gopcan.PCAN_CHANNEL_UNAVAILABLE:
		condition = gocan.Unavailable
	case gopcan.PCAN_CHANNEL_AVAILABLE:
		condition = gocan.Available
	case gopcan.PCAN_CHANNEL_OCCUPIED, gopcan.PCAN_CHANNEL_PCANVIEW:
		condition = gocan.Occupied
	}
	return gocan.ChannelInfo{
		BusType:    BusType,
		Channel:    info.Handle.String(),
		Name:       info.Name,
		Condition:  condition,
		SupportsFD: info.Features&gopcan.FEATURE_FD_CAPABLE != 0,
	}
}

// Driver returns the channel of gopcan for functions which are specific to PCAN, eg. to read parameters
func (b *Bus) Driver() *gopcan.Bus {
	bus, _ := b.driver.(*gopcan.Bus)
	return bus
}

func (b *Bus) Send(msg gocan.Message) error {
	raw, err := toDriverMessage(msg)
	if err != nil {
		return err
	}
	return toError(b.driver.Write(raw))
}

func (b *Bus) Recv(ctx context.Context) (gocan.Message, error) {
	return b.received(b.driver.Read(ctx))
}

func (b *Bus) RecvTimeout(timeout time.Duration) (gocan.Message, error) {
	return b.received(b.driver.ReadTimeout(timeout))
}

func (b *Bus) received(msg gopcan.Message, err error) (gocan.Message, error) {
	if err != nil {
		return gocan.Message{}, toError(err)
	}
	return b.fromDriverMessage(msg), nil
}

func (b *Bus) RecvAll(limit int) ([]gocan.Message, error) {
	msgs, err := b.driver.ReadAll(limit)
	var result []gocan.Message
	for _, msg := range msgs {
		result = append(result, b.fromDriverMessage(msg))
	}
	return result, toError(err)
}

func (b *Bus) SetFilter(from, to uint32, extended bool) error {
	return toError(b.driver.SetFilter(from, to, extended))
}

func (b *Bus) AddFilter(from, to uint32, extended bool) error {
	return toError(b.driver.AddFilter(from, to, extended))
}

func (b *Bus) ResetFilter() error { return toError(b.driver.ResetFilter()) }

func (b *Bus) State() (gocan.BusState, error) {
	// the state of the queues is no state of the bus
	const queues = gopcan.PCAN_ERROR_XMTFULL | gopcan.PCAN_ERROR_QXMTFULL | gopcan.PCAN_ERROR_OVERRUN |
		gopcan.PCAN_ERROR_QOVERRUN | gopcan.PCAN_ERROR_QRCVEMPTY

	status, err := b.driver.Status()
	switch {
	case err != nil:
		return gocan.ErrorActive, toError(err)
	case status&^(gopcan.PCAN_ERROR_ANYBUSERR|queues) != 0:
		return gocan.ErrorActive, &gopcan.Error{Op: "CAN_GetStatus", Status: status}
	case status&gopcan.PCAN_ERROR_BUSOFF != 0:
		return gocan.BusOff, nil
	case status&gopcan.PCAN_ERROR_BUSPASSIVE != 0:
		return gocan.ErrorPassive, nil
	case status&(gopcan.PCAN_ERROR_BUSLIGHT|gopcan.PCAN_ERROR_BUSHEAVY) != 0:
		return gocan.ErrorWarning, nil
	}
	return gocan.ErrorActive, nil
}

func (b *Bus) Reset() error { return toError(b.driver.Reset()) }

// StartTrace implements gocan.Tracer. The maximum size of a file is 100 MB, an empty directory selects the default one
// of the driver. Received messages are only recorded if they are read.
func (b *Bus) StartTrace(dir string, maxSizeMB uint32) error {
	return toError(b.driver.StartTrace(dir, maxSizeMB))
}

func (b *Bus) StopTrace() error { return toError(b.driver.StopTrace()) }

func (b *Bus) Close() error { return toError(b.driver.Close()) }

// toError replaces the errors which are common for all manufacturers
func toError(err error) error {
	switch {
	case errors.Is(err, gopcan.ErrTimeout):
		return gocan.ErrTimeout
	case errors.Is(err, gopcan.ErrClosed):
		return gocan.ErrClosed
	case errors.Is(err, gopcan.ErrListenOnly):
		return gocan.ErrListenOnly
	}
	return err
}

// toDriverMessage converts a message to be sent, its content is validated by gopcan
func toDriverMessage(msg gocan.Message) (gopcan.Message, error) {
	result := gopcan.Message{ID: msg.ID, Data: msg.Data, DLC: msg.DLC}
	for _, flag := range []struct {
		isSet bool
		value gopcan.MessageType
	}{
		{msg.IsExtended, gopcan.PCAN_MESSAGE_EXTENDED},
		{msg.IsFD, gopcan.PCAN_MESSAGE_FD},
		{msg.BitRateSwitch, gopcan.PCAN_MESSAGE_BRS},
		{msg.ErrorStateIndicator, gopcan.PCAN_MESSAGE_ESI},
	} {
		if flag.isSet {
			result.Type |= flag.value
		}
	}
	switch msg.Type {
	case gocan.DataFrame:
	case gocan.RemoteFrame:
		result.Type |= gopcan.PCAN_MESSAGE_RTR
	default:
		return result, fmt.Errorf("gocan: message of type %v can not be sent", msg.Type)
	}
	return result, nil
}

func (b *Bus) fromDriverMessage(msg gopcan.Message) gocan.Message {
	result := gocan.Message{
		ID:                  msg.ID,
		Data:                msg.Data,
		DLC:                 msg.DLC,
		IsExtended:          msg.Is(gopcan.PCAN_MESSAGE_EXTENDED),
		IsFD:                msg.Is(gopcan.PCAN_MESSAGE_FD),
		BitRateSwitch:       msg.Is(gopcan.PCAN_MESSAGE_BRS),
		ErrorStateIndicator: msg.Is(gopcan.PCAN_MESSAGE_ESI),
		IsEcho:              msg.Is(gopcan.PCAN_MESSAGE_ECHO),
		Channel:             b.channel,
		Timestamp:           msg.Timestamp,
	}
	switch {
	case msg.Is(gopcan.PCAN_MESSAGE_STATUS):
		result.Type = gocan.StatusFrame
	case msg.Is(gopcan.PCAN_MESSAGE_ERRFRAME):
		result.Type = gocan.ErrorFrame
	case msg.Is(gopcan.PCAN_MESSAGE_RTR):
		result.Type = gocan.RemoteFrame
	}
	return result
}
