package pcan

import (
	"errors"
	"fmt"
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
	Uninitialize() (TPCANStatus, error)
}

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
}

// Convenient method for creating and initiating a pcanBus with multiple default parameters channel
func NewPCANBus(config *gocan.Config) (gocan.Bus, error) {

	var baud TPCANBaudrate
	var bitrateFD TPCANBitrateFD
	var handle TPCANHandle
	var ok = false

	// load api if not done already
	if err := LoadAPI(); err != nil {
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

		// set bus parameter depending on config
		var states = map[gocan.BusState]TPCANParameterValue{gocan.ACTIVE: PCAN_PARAMETER_OFF, gocan.PASSIVE: PCAN_PARAMETER_ON}
		SetParameter(newBus.Handle, PCAN_LISTEN_ONLY, states[config.BusState])

		// setting for receiving functions
		var conv = map[bool]TPCANParameterValue{false: PCAN_PARAMETER_OFF, true: PCAN_PARAMETER_ON}
		SetParameter(newBus.Handle, PCAN_ALLOW_STATUS_FRAMES, conv[config.RecvStatusFrames])
		SetParameter(newBus.Handle, PCAN_ALLOW_RTR_FRAMES, conv[config.RecvRTRFrames])
		SetParameter(newBus.Handle, PCAN_ALLOW_ERROR_FRAMES, conv[config.RecvErrorFrames])
		SetParameter(newBus.Handle, PCAN_ALLOW_ECHO_FRAMES, conv[config.RecvEchoFrames])

		return newBus, err
	}
}

// Initializes PCANStandardBus channel
func (p *pcanBus) Initialize() error {

	if p.Config.IsFD {
		return errors.New("pcan FD not implemented")
	}

	status, device, err := gopcan.Initialize(p.Handle, p.Bitrate, p.HWType, p.IOPort, p.Interrupt)
	if err := evalRetval(status, err); err != nil {
		return err
	}
	p.device = device
	return nil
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
	var msgType gocan.MessageType

	// determine message frame type
	switch msg.MsgType {
	case PCAN_MESSAGE_STANDARD, PCAN_MESSAGE_EXTENDED:
		msgType = gocan.DataFrame
	case PCAN_MESSAGE_RTR:
		msgType = gocan.RemoteFrame
	case PCAN_MESSAGE_ERRFRAME, PCAN_MESSAGE_STATUS:
		msgType = gocan.ErrorFrame
	}

	micros := uint64(timestamp.Micros) + 1000*uint64(timestamp.Millis) + 0x100000000*1000*uint64(timestamp.MillisOverflow)

	return &gocan.Message{
		ID:         gocan.MessageID(msg.ID),
		TimeStamp:  bootTimeEpoch + micros/(1000*1000),
		Type:       msgType,
		Data:       msg.Data[:getLengthFromDLC(msg.DLC)],
		DLC:        msg.DLC,
		Channel:    p.Config.Channel,
		IsExtended: msg.MsgType == PCAN_MESSAGE_EXTENDED,
	}
}

// Sends message over PCAN channel
func (p *pcanBus) Send(msg *gocan.Message) error {

	msgType := PCAN_MESSAGE_STANDARD
	if msg.IsExtended {
		msgType = PCAN_MESSAGE_EXTENDED
	}
	var pcanMsg = TPCANMsg{
		ID:      TPCANMsgID(msg.ID),
		MsgType: msgType,
		DLC:     getDLCFromLength(len(msg.Data)),
	}
	copy(pcanMsg.Data[:], msg.Data)

	return evalRetval(p.device.Write(&pcanMsg))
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

// Shuts channel down and closes connection
func (p *pcanBus) Shutdown() error {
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

// Returns the channel condition as a level for availablity
func (p *pcanBus) ChannelCondition2() (gocan.ChannelCondition, error) {
	var cond gocan.ChannelCondition = gocan.Invalid
	state, val, err := GetParameter(p.Handle, PCAN_CHANNEL_CONDITION)

	condition := TPCANCHannelCondition(val)
	if (condition & PCAN_CHANNEL_AVAILABLE) == PCAN_CHANNEL_AVAILABLE {
		cond = gocan.Available
	} else if (condition & PCAN_CHANNEL_OCCUPIED) == PCAN_CHANNEL_OCCUPIED {
		cond = gocan.Occupied
	} else if (condition & PCAN_CHANNEL_PCANVIEW) == PCAN_CHANNEL_PCANVIEW {
		cond = gocan.Occupied
	} else if (condition & PCAN_CHANNEL_UNAVAILABLE) == PCAN_CHANNEL_UNAVAILABLE {
		cond = gocan.Unavailable
	}

	return cond, evalRetval(state, err)
}

// Returns the channel condition as a level for availablity
func (p *pcanBus) ChannelCondition() (gocan.ChannelCondition, error) {
	var buf uint32
	var cond gocan.ChannelCondition = gocan.Invalid
	state, err := GetValue(p.Handle, PCAN_CHANNEL_CONDITION, unsafe.Pointer(&buf), uint32(unsafe.Sizeof(buf)))

	if (buf & uint32(PCAN_CHANNEL_AVAILABLE)) == uint32(PCAN_CHANNEL_AVAILABLE) {
		cond = gocan.Available
	} else if (buf & uint32(PCAN_CHANNEL_OCCUPIED)) == uint32(PCAN_CHANNEL_OCCUPIED) {
		cond = gocan.Occupied
	} else if (buf & uint32(PCAN_CHANNEL_PCANVIEW)) == uint32(PCAN_CHANNEL_PCANVIEW) {
		cond = gocan.Occupied
	} else if (buf & uint32(PCAN_CHANNEL_UNAVAILABLE)) == uint32(PCAN_CHANNEL_UNAVAILABLE) {
		cond = gocan.Unavailable
	}

	return cond, evalRetval(state, err)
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
	if err != nil {
		return err
	}
	if ret != PCAN_ERROR_OK {
		return fmt.Errorf("could not retrieve error text for pcan error %v", status)
	}

	var numBytes = 0
	for i, b := range buffer {
		if b == 0 {
			numBytes = i
			break
		}
	}
	return errors.New(string(buffer[:numBytes]))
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

// Convert a CAN DLC value into the actual data length of the CAN/CAN-FD frame.
// dlc: A value between 0 and 15 (CAN and FD DLC range)
// returns: The message length represented by the DLC
func getLengthFromDLC(dlc uint8) int {

	if dlc <= 8 {
		return int(dlc)
	} else if dlc >= 15 {
		return LENGTH_DATA_CANFD_MESSAGE
	} else {
		switch dlc {
		case 9:
			return 12
		case 10:
			return 16
		case 11:
			return 20
		case 12:
			return 24
		case 13:
			return 32
		case 14:
			return 48
		default:
			return int(dlc)
		}
	}
}

// Convert the the actual data length of the CAN/CAN-FD into the frame CAN DLC value.
// length: Length in number of bytes (0-64). Only supported until MaxLengthDataCANFDMessage!
// returns: The message length represented by the DLC
func getDLCFromLength(length int) uint8 {

	if length <= 8 {
		return uint8(length)
	}

	for dlc, nofBytes := range CAN_FD_DLC {
		if nofBytes >= uint8(length) {
			return uint8(dlc)
		}
	}
	return 15 // max DLC possible in a CAN FD message
}
