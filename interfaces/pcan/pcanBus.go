package pcan

import (
	"bytes"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/morgadow/gocan"
	gopcan "github.com/morgadow/gopcan/pcan"
)

// defines and singleton values
const StandardLanguage = LanguageNeutral // selected language for error messages
const PositionStateInDataStatusFrame = 3 // position of TPCANStatus inside a StatusFrame message
var bootTimeEpoch uint64 = 0             // Message epoch time / TODO implement this to be not zero but the correct epoch time (datasheet or maybe python implementation)

var (
	PCAN_DEFAULT_HW_TYPE   TPCANType = PCAN_TYPE_ISA // Default hardware type for a plug-n-play channel
	PCAN_DEFAULT_IO_PORT   uint32    = 0x02A0        // Default IO port for a plug-n-play channel
	PCAN_DEFAULT_INTERRUPT uint16    = 11            // Default interrupt id for a plug-n-play channel
)

// errors
var (
	ErrInvalidChannel  = errors.New("invalid channel selected")
	ErrInvalidBaudRate = errors.New("invalid baudrate selected")
	ErrInvalidBusState = errors.New("invalid bus state selected")
	ErrListenOnly      = errors.New("sending is not possible as the bus state is PASSIVE")
)

// All available standard baud rates for PCAN Channels (defining custom is theoretically possible)
// Defined this way to improve config file suppport
var IntToBaudrate = map[uint32]TPCANBaudrate{
	1000000: PCAN_BAUD_1M,
	800000:  PCAN_BAUD_800K,
	500000:  PCAN_BAUD_500K,
	250000:  PCAN_BAUD_250K,
	125000:  PCAN_BAUD_125K,
	100000:  PCAN_BAUD_100K,
	95000:   PCAN_BAUD_95K,
	83000:   PCAN_BAUD_83K,
	50000:   PCAN_BAUD_50K,
	47000:   PCAN_BAUD_47K,
	33000:   PCAN_BAUD_33K,
	20000:   PCAN_BAUD_20K,
	10000:   PCAN_BAUD_10K,
	5000:    PCAN_BAUD_5K,
}
var BaudrateToInt = map[TPCANBaudrate]uint32{
	PCAN_BAUD_1M:   1000000,
	PCAN_BAUD_800K: 800000,
	PCAN_BAUD_500K: 500000,
	PCAN_BAUD_250K: 250000,
	PCAN_BAUD_125K: 125000,
	PCAN_BAUD_100K: 100000,
	PCAN_BAUD_95K:  95000,
	PCAN_BAUD_83K:  83000,
	PCAN_BAUD_50K:  50000,
	PCAN_BAUD_47K:  47000,
	PCAN_BAUD_33K:  33000,
	PCAN_BAUD_20K:  20000,
	PCAN_BAUD_10K:  10000,
	PCAN_BAUD_5K:   5000,
}

// All available PCAN Channels
// Defined this way to improve config file suppport
var StringToChannel = map[string]TPCANHandle{
	"PCAN_NONEBUS": PCAN_NONEBUS,

	"PCAN_ISABUS1": PCAN_ISABUS1,
	"PCAN_ISABUS2": PCAN_ISABUS2,
	"PCAN_ISABUS3": PCAN_ISABUS3,
	"PCAN_ISABUS4": PCAN_ISABUS4,
	"PCAN_ISABUS5": PCAN_ISABUS5,
	"PCAN_ISABUS6": PCAN_ISABUS6,
	"PCAN_ISABUS7": PCAN_ISABUS7,
	"PCAN_ISABUS8": PCAN_ISABUS8,

	"PCAN_DNGBUS1": PCAN_DNGBUS1,

	"PCAN_PCIBUS1":  PCAN_PCIBUS1,
	"PCAN_PCIBUS2":  PCAN_PCIBUS2,
	"PCAN_PCIBUS3":  PCAN_PCIBUS3,
	"PCAN_PCIBUS4":  PCAN_PCIBUS4,
	"PCAN_PCIBUS5":  PCAN_PCIBUS5,
	"PCAN_PCIBUS6":  PCAN_PCIBUS6,
	"PCAN_PCIBUS7":  PCAN_PCIBUS7,
	"PCAN_PCIBUS8":  PCAN_PCIBUS8,
	"PCAN_PCIBUS9":  PCAN_PCIBUS9,
	"PCAN_PCIBUS10": PCAN_PCIBUS10,
	"PCAN_PCIBUS11": PCAN_PCIBUS11,
	"PCAN_PCIBUS12": PCAN_PCIBUS12,
	"PCAN_PCIBUS13": PCAN_PCIBUS13,
	"PCAN_PCIBUS14": PCAN_PCIBUS14,
	"PCAN_PCIBUS15": PCAN_PCIBUS15,
	"PCAN_PCIBUS16": PCAN_PCIBUS16,

	"PCAN_USBBUS1":  PCAN_USBBUS1,
	"PCAN_USBBUS2":  PCAN_USBBUS2,
	"PCAN_USBBUS3":  PCAN_USBBUS3,
	"PCAN_USBBUS4":  PCAN_USBBUS4,
	"PCAN_USBBUS5":  PCAN_USBBUS5,
	"PCAN_USBBUS6":  PCAN_USBBUS6,
	"PCAN_USBBUS7":  PCAN_USBBUS7,
	"PCAN_USBBUS8":  PCAN_USBBUS8,
	"PCAN_USBBUS9":  PCAN_USBBUS9,
	"PCAN_USBBUS10": PCAN_USBBUS10,
	"PCAN_USBBUS11": PCAN_USBBUS11,
	"PCAN_USBBUS12": PCAN_USBBUS12,
	"PCAN_USBBUS13": PCAN_USBBUS13,
	"PCAN_USBBUS14": PCAN_USBBUS14,
	"PCAN_USBBUS15": PCAN_USBBUS15,
	"PCAN_USBBUS16": PCAN_USBBUS16,

	"PCAN_PCCBUS1": PCAN_PCCBUS1,
	"PCAN_PCCBUS2": PCAN_PCCBUS2,

	"PCAN_LANBUS1":  PCAN_LANBUS1,
	"PCAN_LANBUS2":  PCAN_LANBUS2,
	"PCAN_LANBUS3":  PCAN_LANBUS3,
	"PCAN_LANBUS4":  PCAN_LANBUS4,
	"PCAN_LANBUS5":  PCAN_LANBUS5,
	"PCAN_LANBUS6":  PCAN_LANBUS6,
	"PCAN_LANBUS7":  PCAN_LANBUS7,
	"PCAN_LANBUS8":  PCAN_LANBUS8,
	"PCAN_LANBUS9":  PCAN_LANBUS9,
	"PCAN_LANBUS10": PCAN_LANBUS10,
	"PCAN_LANBUS11": PCAN_LANBUS11,
	"PCAN_LANBUS12": PCAN_LANBUS12,
	"PCAN_LANBUS13": PCAN_LANBUS13,
	"PCAN_LANBUS14": PCAN_LANBUS14,
	"PCAN_LANBUS15": PCAN_LANBUS15,
	"PCAN_LANBUS16": PCAN_LANBUS16,
}
var ChannelToString = map[TPCANHandle]string{
	PCAN_NONEBUS:  "PCAN_NONEBUS",
	PCAN_ISABUS1:  "PCAN_ISABUS1",
	PCAN_ISABUS2:  "PCAN_ISABUS2",
	PCAN_ISABUS3:  "PCAN_ISABUS3",
	PCAN_ISABUS4:  "PCAN_ISABUS4",
	PCAN_ISABUS5:  "PCAN_ISABUS5",
	PCAN_ISABUS6:  "PCAN_ISABUS6",
	PCAN_ISABUS7:  "PCAN_ISABUS7",
	PCAN_ISABUS8:  "PCAN_ISABUS8",
	PCAN_DNGBUS1:  "PCAN_DNGBUS1",
	PCAN_PCIBUS1:  "PCAN_PCIBUS1",
	PCAN_PCIBUS2:  "PCAN_PCIBUS2",
	PCAN_PCIBUS3:  "PCAN_PCIBUS3",
	PCAN_PCIBUS4:  "PCAN_PCIBUS4",
	PCAN_PCIBUS5:  "PCAN_PCIBUS5",
	PCAN_PCIBUS6:  "PCAN_PCIBUS6",
	PCAN_PCIBUS7:  "PCAN_PCIBUS7",
	PCAN_PCIBUS8:  "PCAN_PCIBUS8",
	PCAN_PCIBUS9:  "PCAN_PCIBUS9",
	PCAN_PCIBUS10: "PCAN_PCIBUS10",
	PCAN_PCIBUS11: "PCAN_PCIBUS11",
	PCAN_PCIBUS12: "PCAN_PCIBUS12",
	PCAN_PCIBUS13: "PCAN_PCIBUS13",
	PCAN_PCIBUS14: "PCAN_PCIBUS14",
	PCAN_PCIBUS15: "PCAN_PCIBUS15",
	PCAN_PCIBUS16: "PCAN_PCIBUS16",
	PCAN_USBBUS1:  "PCAN_USBBUS1",
	PCAN_USBBUS2:  "PCAN_USBBUS2",
	PCAN_USBBUS3:  "PCAN_USBBUS3",
	PCAN_USBBUS4:  "PCAN_USBBUS4",
	PCAN_USBBUS5:  "PCAN_USBBUS5",
	PCAN_USBBUS6:  "PCAN_USBBUS6",
	PCAN_USBBUS7:  "PCAN_USBBUS7",
	PCAN_USBBUS8:  "PCAN_USBBUS8",
	PCAN_USBBUS9:  "PCAN_USBBUS9",
	PCAN_USBBUS10: "PCAN_USBBUS10",
	PCAN_USBBUS11: "PCAN_USBBUS11",
	PCAN_USBBUS12: "PCAN_USBBUS12",
	PCAN_USBBUS13: "PCAN_USBBUS13",
	PCAN_USBBUS14: "PCAN_USBBUS14",
	PCAN_USBBUS15: "PCAN_USBBUS15",
	PCAN_USBBUS16: "PCAN_USBBUS16",
	PCAN_PCCBUS1:  "PCAN_PCCBUS1",
	PCAN_PCCBUS2:  "PCAN_PCCBUS2",
	PCAN_LANBUS1:  "PCAN_LANBUS1",
	PCAN_LANBUS2:  "PCAN_LANBUS2",
	PCAN_LANBUS3:  "PCAN_LANBUS3",
	PCAN_LANBUS4:  "PCAN_LANBUS4",
	PCAN_LANBUS5:  "PCAN_LANBUS5",
	PCAN_LANBUS6:  "PCAN_LANBUS6",
	PCAN_LANBUS7:  "PCAN_LANBUS7",
	PCAN_LANBUS8:  "PCAN_LANBUS8",
	PCAN_LANBUS9:  "PCAN_LANBUS9",
	PCAN_LANBUS10: "PCAN_LANBUS10",
	PCAN_LANBUS11: "PCAN_LANBUS11",
	PCAN_LANBUS12: "PCAN_LANBUS12",
	PCAN_LANBUS13: "PCAN_LANBUS13",
	PCAN_LANBUS14: "PCAN_LANBUS14",
	PCAN_LANBUS15: "PCAN_LANBUS15",
	PCAN_LANBUS16: "PCAN_LANBUS16",
}

// List of valid data lengths for a CAN FD message
var CAN_FD_DLC = [...]uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 12, 16, 20, 24, 32, 48, 64}

// device is an open channel of gopcan, replaced in unit tests
type device interface {
	ReadWithTimeout(timeout int) (TPCANStatus, *TPCANMsg, *TPCANTimestamp, error)
	Write(msg *TPCANMsg) (TPCANStatus, error)
	SetParameter(param TPCANParameter, val TPCANParameterValue) (TPCANStatus, error)
	Reset() (TPCANStatus, error)
	Uninitialize() (TPCANStatus, error)
}

// replaced in unit tests
var (
	loadAPI       = LoadAPI
	setListenOnly = gopcan.SetListenOnly
	openDevice    = func(p *pcanBus) (TPCANStatus, device, error) {
		return gopcan.Initialize(p.Handle, p.Bitrate, p.HWType, p.IOPort, p.Interrupt)
	}
)

// pcanBus PCAN BusIf capable of sending and reading CAN messages
type pcanBus struct {
	Config    gocan.Config
	Handle    TPCANHandle
	Bitrate   TPCANBaudrate  // only set if not a FD channel
	BitrateFD TPCANBitrateFD // only set if a FD channel
	HWType    TPCANType      // only for non plug´n´play devices and currently not used
	IOPort    uint32         // only for non plug´n´play devices and currently not used
	Interrupt uint16         // only for non plug´n´play devices and currently not used
	device    device
	closed    atomic.Bool
}

// Convenient method for creating and initiating a pcanBus with multiple default parameters channel
func NewPCANBus(config *gocan.Config) (gocan.Bus, error) {

	var baud TPCANBaudrate
	var bitrateFD TPCANBitrateFD
	var handle TPCANHandle
	var ok = false

	// load api if not done already
	if err := loadAPI(); err != nil {
		return nil, err
	}

	// create bus
	if config.IsFD {
		return nil, errors.New("CANFD not implemented error")
	} else {

		if handle, ok = StringToChannel[config.Channel]; !ok {
			return nil, ErrInvalidChannel
		}
		if baud, ok = IntToBaudrate[config.BaudRate]; !ok {
			return nil, ErrInvalidBaudRate
		}
		if config.BusState != gocan.ACTIVE && config.BusState != gocan.PASSIVE {
			return nil, ErrInvalidBusState
		}

		newBus := &pcanBus{
			Config:    *config,
			Handle:    handle,
			Bitrate:   baud,
			BitrateFD: bitrateFD,
			HWType:    PCAN_DEFAULT_HW_TYPE,   // default value, might not work for all types of handles PCAN_DEFAULT_HW_TYPE = PCAN_TYPE_ISA
			IOPort:    PCAN_DEFAULT_IO_PORT,   // default value, might not work for all types of handles	PCAN_DEFAULT_IO_PORT = 0x02A0
			Interrupt: PCAN_DEFAULT_INTERRUPT, // default value, might not work for all types of handles	PCAN_DEFAULT_INTERRUPT = 11
		}
		err := newBus.Initialize()
		if err != nil {
			return nil, err
		}

		return newBus, nil
	}
}

// Initializes PCANStandardBus channel
func (p *pcanBus) Initialize() error {

	if p.Config.IsFD {
		return errors.New("pcan FD not implemented")
	}

	// has to be set before opening the channel to never be active on the bus
	passive := p.Config.BusState == gocan.PASSIVE
	status, err := setListenOnly(p.Handle, passive)
	if err != nil {
		return err
	}
	if passive && status != PCAN_ERROR_OK { // channels without support for listen-only are always active, eg. LAN devices
		return fmt.Errorf("could not activate listen-only mode: %w", getFormattedError(status))
	}

	status, device, err := openDevice(p)
	if err := evalRetval(status, err); err != nil {
		return err
	}
	if err := configureDevice(device, &p.Config); err != nil {
		_, _ = device.Uninitialize()
		return err
	}
	p.device = device
	p.closed.Store(false)
	return nil
}

// configureDevice selects the received types of frames
func configureDevice(device device, config *gocan.Config) error {
	for _, setting := range []struct {
		name   string
		param  TPCANParameter
		enable bool
	}{
		{"status frames", PCAN_ALLOW_STATUS_FRAMES, config.RecvStatusFrames},
		{"RTR frames", PCAN_ALLOW_RTR_FRAMES, config.RecvRTRFrames},
		{"error frames", PCAN_ALLOW_ERROR_FRAMES, config.RecvErrorFrames},
		{"echo frames", PCAN_ALLOW_ECHO_FRAMES, config.RecvEchoFrames},
	} {
		val := PCAN_PARAMETER_OFF
		if setting.enable {
			val = PCAN_PARAMETER_ON
		}
		status, err := device.SetParameter(setting.param, val)
		if status == PCAN_ERROR_ILLPARAMTYPE && err == nil && !setting.enable {
			continue // not supported by the device, so there is nothing to deactivate
		}
		if err := evalRetval(status, err); err != nil {
			return fmt.Errorf("could not configure receiving of %s: %w", setting.name, err)
		}
	}

	// remove frames which were received before they have been deactivated, eg. the initial status frame
	return evalRetval(device.Reset())
}

// Returns message from PCANStandardBus
// timeout: Timeout for receiving message from CAN bus in milliseconds (if set below zero, no timeout is set)
// Note: Returns nil without an error if no message was received during the timeout
func (p *pcanBus) Recv(timeout int) (*gocan.Message, error) {
	start := time.Now()
	remaining := timeout
	for {
		msg, empty, err := p.read(remaining)
		if msg != nil || empty || err != nil {
			return msg, err
		}

		// a bus state was reported without a message, keep on waiting
		if timeout >= 0 {
			remaining = timeout - int(time.Since(start).Milliseconds())
			if remaining <= 0 {
				return nil, nil
			}
		}
		time.Sleep(time.Millisecond)
	}
}

// read reads a single message. If there is none, empty indicates that the receive queue is empty.
//
// The driver also reports the state of the bus when reading, which is no reading error and can be retrieved by Status():
//   - Together with a message, the state is ignored and the message returned.
//   - Without a message, error counter warnings and invalid frames on the bus are ignored, as the controller recovers from them.
//   - All other states like bus-off, lost messages or a closed channel are returned as error.
func (p *pcanBus) read(timeout int) (msg *gocan.Message, empty bool, err error) {
	const recoverable = PCAN_ERROR_BUSLIGHT | PCAN_ERROR_BUSHEAVY | PCAN_ERROR_BUSPASSIVE | PCAN_ERROR_ILLDATA

	status, rawMsg, timestamp, err := p.device.ReadWithTimeout(timeout)
	switch {
	case err != nil:
		return nil, false, err
	case rawMsg != nil:
		return p.convertMessage(rawMsg, timestamp), false, nil
	case status&PCAN_ERROR_QRCVEMPTY != 0:
		return nil, true, nil
	case status&^recoverable == 0:
		return nil, false, nil
	default:
		return nil, false, evalRetval(status, nil)
	}
}

// Converts a message of the driver
func (p *pcanBus) convertMessage(msg *TPCANMsg, timestamp *TPCANTimestamp) *gocan.Message {
	// the message type is a bit field, eg. an echo of an extended remote frame sets three bits
	is := func(flag TPCANMessageType) bool { return msg.MsgType&flag != 0 }

	msgType := gocan.DataFrame
	switch {
	case is(PCAN_MESSAGE_ERRFRAME | PCAN_MESSAGE_STATUS):
		msgType = gocan.ErrorFrame
	case is(PCAN_MESSAGE_RTR):
		msgType = gocan.RemoteFrame
	}

	micros := uint64(timestamp.Micros) + 1000*uint64(timestamp.Millis) + 0x100000000*1000*uint64(timestamp.MillisOverflow)

	return &gocan.Message{
		ID:              gocan.MessageID(msg.ID),
		TimeStamp:       bootTimeEpoch + micros/(1000*1000),
		TimeStampMicros: bootTimeEpoch*1000*1000 + micros,
		Type:            msgType,
		Data:            msg.Data[:min(int(msg.DLC), len(msg.Data))], // a DLC of 9 to 15 is valid and means 8 bytes
		DLC:             msg.DLC,
		Channel:         p.Config.Channel,
		IsExtended:      is(PCAN_MESSAGE_EXTENDED),
		IsEcho:          is(PCAN_MESSAGE_ECHO),
	}
}

// Sends message over PCAN channel. Data and remote frames can be sent.
// The DLC is only used for remote frames, which request data of this length but do not contain any
func (p *pcanBus) Send(msg *gocan.Message) error {
	if p.Config.BusState == gocan.PASSIVE {
		return ErrListenOnly // the driver does not report an error in this case
	}
	rawMsg, err := toRawMessage(msg)
	if err != nil {
		return err
	}
	return evalRetval(p.device.Write(rawMsg))
}

// toRawMessage validates and converts a message to be sent
func toRawMessage(msg *gocan.Message) (*TPCANMsg, error) {
	if msg == nil {
		return nil, errors.New("can not send message: message is nil")
	}
	if msg.IsFD {
		return nil, errors.New("can not send message: CAN FD is not implemented")
	}

	rawMsg := &TPCANMsg{ID: TPCANMsgID(msg.ID), MsgType: PCAN_MESSAGE_STANDARD}
	maxID := gocan.MessageID(0x7FF)
	if msg.IsExtended {
		rawMsg.MsgType = PCAN_MESSAGE_EXTENDED
		maxID = 0x1FFFFFFF
	}
	if msg.ID > maxID {
		return nil, fmt.Errorf("can not send message: ID 0x%X exceeds 0x%X", uint32(msg.ID), uint32(maxID))
	}

	switch msg.Type {
	case gocan.DataFrame:
		if len(msg.Data) > LENGTH_DATA_CAN_MESSAGE {
			return nil, fmt.Errorf("can not send message: got %d data bytes, maximum is %d", len(msg.Data), LENGTH_DATA_CAN_MESSAGE)
		}
		rawMsg.DLC = uint8(copy(rawMsg.Data[:], msg.Data))
	case gocan.RemoteFrame:
		if msg.DLC > LENGTH_DATA_CAN_MESSAGE {
			return nil, fmt.Errorf("can not send message: DLC %d exceeds %d", msg.DLC, LENGTH_DATA_CAN_MESSAGE)
		}
		rawMsg.MsgType |= PCAN_MESSAGE_RTR
		rawMsg.DLC = msg.DLC
	default:
		return nil, fmt.Errorf("can not send message: invalid message type %d", msg.Type)
	}
	return rawMsg, nil
}

// Convenient function to check PCANStandardBus for PCAN_ERROR_OK Status, other bus errors are ignored
func (p *pcanBus) StatusIsOkay() (bool, error) {
	ret, err := GetStatus(p.Handle)
	return ret == PCAN_ERROR_OK, err
}

// Returns Status of PCANStandardBus channel
func (p *pcanBus) Status() (uint32, error) {
	state, err := GetStatus(p.Handle)
	return uint32(state), evalRetval(state, err)
}

// Returns State of PCANStandardBus channel
func (p *pcanBus) State() gocan.BusState {
	return p.Config.BusState
}

// Reads from device buffer until it has no more messages stored with an optional message limit
// If limit is set to zero, no limit will will be used
// Note: If reading fails, the messages read so far are returned together with the error
func (p *pcanBus) ReadBuffer(limit uint16) ([]gocan.Message, error) {
	var msgs []gocan.Message

	withoutMsg := 0 // reads without a message in a row, limited to never loop endlessly on a disturbed bus
	for (limit == 0 || len(msgs) < int(limit)) && withoutMsg < 10 {
		msg, empty, err := p.read(0)
		if err != nil {
			return msgs, err
		}
		if empty {
			break
		}
		if msg == nil {
			withoutMsg++
			continue
		}
		withoutMsg = 0
		msgs = append(msgs, *msg)
	}
	return msgs, nil
}

// Retrieves a TPCANParameter value from channel or device (only work for simple parameters)
func (p *pcanBus) GetParameter(param TPCANParameter) (TPCANParameterValue, error) {
	state, val, err := GetParameter(p.Handle, param)
	return val, evalRetval(state, err)
}

// Configures a TPCANParameter from channel or device (only work for simple parameters)
func (p *pcanBus) SetParameter(param TPCANParameter, val TPCANParameterValue) error {
	state, err := SetParameter(p.Handle, param, val)
	return evalRetval(state, err)
}

// Retrieves a TPCANParameter value from channel or device
func (p *pcanBus) GetValue(param TPCANParameter) (uint32, error) {
	var buf uint32
	state, err := GetValue(p.Handle, param, unsafe.Pointer(&buf), uint32(unsafe.Sizeof(buf)))
	return buf, evalRetval(state, err)
}

// Configures a TPCANParameter from channel or device
func (p *pcanBus) SetValue(param TPCANParameter, val TPCANParameterValue) error {
	state, err := SetParameter(p.Handle, param, val)
	return evalRetval(state, err)
}

// Apply message filter to PCANStandardBus channel
func (p *pcanBus) SetFilter(fromID gocan.MessageID, toID gocan.MessageID, mode uint8) error {
	state, err := SetFilter(p.Handle, TPCANMsgID(fromID), TPCANMsgID(toID), TPCANMode(mode))
	return evalRetval(state, err)
}

// Removes set message filter
func (p *pcanBus) ResetFilter() error {
	state, err := ResetFilter(p.Handle)
	return evalRetval(state, err)
}

// Resets PCANStandardBus in order to gain PCAN_ERROR_OK Status
func (p *pcanBus) Reset() error {
	state, err := Reset(p.Handle)
	return evalRetval(state, err)
}

// Shuts channel down and closes connection. Does nothing if this was done before.
// Note: Messages which are not transmitted yet might be lost
func (p *pcanBus) Shutdown() error {
	if !p.closed.CompareAndSwap(false, true) {
		return nil
	}
	return evalRetval(p.device.Uninitialize())
}

// Turn on or off flashing of the device's LED for physical identification purposes
func (p *pcanBus) SetLEDState(ledState bool) error {
	val := PCAN_PARAMETER_OFF
	if ledState {
		val = PCAN_PARAMETER_ON
	}
	state, err := SetParameter(p.Handle, PCAN_CHANNEL_IDENTIFYING, val)
	return evalRetval(state, err)
}

// Deprecated: Use ChannelCondition
func (p *pcanBus) ChannelCondition2() (gocan.ChannelCondition, error) {
	return p.ChannelCondition()
}

// Returns the channel condition as a level for availablity
// Note: Channels used by PCAN-View are occupied, although a connection with the same baud rate is possible
func (p *pcanBus) ChannelCondition() (gocan.ChannelCondition, error) {
	status, val, err := GetParameter(p.Handle, PCAN_CHANNEL_CONDITION)
	if err := evalRetval(status, err); err != nil {
		return gocan.Invalid, err
	}
	return toChannelCondition(TPCANCHannelCondition(val)), nil
}

func toChannelCondition(condition TPCANCHannelCondition) gocan.ChannelCondition {
	switch condition {
	case PCAN_CHANNEL_UNAVAILABLE:
		return gocan.Unavailable
	case PCAN_CHANNEL_AVAILABLE:
		return gocan.Available
	case PCAN_CHANNEL_OCCUPIED, PCAN_CHANNEL_PCANVIEW:
		return gocan.Occupied
	default:
		return gocan.Invalid
	}
}

// Starts recording a trace on given path with a max file size in MB
// filePath: existing directory in which the trace files are created
// maxFileSize: trace file is splitted in files with this maximum size of file in MB; set to zero to have a infinite large trace file (max is 100 MB)
// Note: A trace file only gets filled if the Recv() function is called!
func (p *pcanBus) TraceStart(filePath string, maxFileSize uint32) error {
	return evalRetval(channelBus(p.Handle).StartTrace(filePath, maxFileSize))
}

// Stops recording currently running trace
func (p *pcanBus) TraceStop() error {
	state, err := SetParameter(p.Handle, PCAN_TRACE_STATUS, PCAN_PARAMETER_OFF)
	return evalRetval(state, err)
}

// Uninitializes all PCAN Channels initialized by CAN_Initialize
func ShutdownAllHandles() error {
	return evalRetval(gopcan.ShutdownAllHandles())
}

// Returns the handles of all channels which are attached to the system, including channels which are already in use
func AttachedChannels() ([]TPCANHandle, error) {
	return gopcan.AttachedChannels()
}

// Returns information about all existing PCAN channels on a system in a single call, regardless of their current availability
func AttachedChannels_Extended() ([]TPCANChannelInformation, error) {
	return gopcan.AttachedChannels_Extended()
}

// Returns the names of all channels which are attached to the system, including channels which are already in use
func AttachedChannelsNames() ([]string, error) {
	channels, err := AttachedChannels()
	if err != nil {
		return nil, err
	}

	names := make([]string, len(channels))
	for i := range channels {
		names[i] = ChannelToString[channels[i]]
	}

	return names, nil
}

// Returns the amount of PCAN channels existing on a system, regardless of their current availability
func AttachedChannelsCount() (uint32, error) {
	status, count, err := gopcan.AttachedChannelsCount()
	return count, evalRetval(status, err)
}

// Uses the API function to get string description for any TPCANStatus
// status: PCAN Status returned from api
func getFormattedError(status TPCANStatus) error {

	// if no error, do not convert to error but return nil
	if status == PCAN_ERROR_OK {
		return nil
	}

	ret, buffer, err := GetErrorText(status, StandardLanguage)
	if err != nil || ret != PCAN_ERROR_OK {
		return fmt.Errorf("pcan error 0x%X", uint32(status))
	}
	text, _, _ := bytes.Cut(buffer[:], []byte{0})
	return errors.New(string(text))
}

// helper function handles the API return bus state and error and evaluates final error
// status: PCAN Status returned from api
// err: error returned from api and syscall
func evalRetval(status TPCANStatus, err error) error {
	if err != nil {
		return err
	}
	if status != PCAN_ERROR_OK {
		err = getFormattedError(status)
	}
	return err
}
