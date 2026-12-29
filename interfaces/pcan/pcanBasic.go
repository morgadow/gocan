package pcan

import (
	"unsafe"

	gopcan "github.com/morgadow/gopcan/pcan"
)

/* Direct access to the PCAN driver. All calls are forwarded to the gopcan package. */

// errrors
var ErrAPINotLoadedOrFound = gopcan.ErrAPINotLoaded

// Loads PCAN API (.dll) file
func LoadAPI() error { return gopcan.LoadAPI() }

// Unloads PCAN API (.dll) file
func UnloadAPI() error { return gopcan.UnloadAPI() }

// channelBus gives access to the functions of gopcan for a channel which was not opened by gopcan
func channelBus(channel TPCANHandle) *gopcan.TPCANBus { return &gopcan.TPCANBus{Handle: channel} }

// Initializes a basic plugNplay PCAN Channel
// Channel: The handle of a PCAN Channel
// baudRate: The speed for the communication (BTR0BTR1 code)
func InitializeBasic(channel TPCANHandle, baudRate TPCANBaudrate) (TPCANStatus, error) {
	return gopcan.APIInitializeBasic(channel, baudRate)
}

// Initializes a advanced PCAN Channel
// Channel: The handle of a PCAN Channel
// baudRate: The speed for the communication (BTR0BTR1 code)
// hwType: Non-PnP: The type of hardware and operation mode
// ioPort: Non-PnP: The I/O address for the parallel port
// interrupt: Non-PnP: Interrupt number of the parallel por
func Initialize(channel TPCANHandle, baudRate TPCANBaudrate, hwType TPCANType, ioPort uint32, interrupt uint16) (TPCANStatus, error) {
	return gopcan.APIInitialize(channel, baudRate, hwType, ioPort, interrupt)
}

// Initializes a FD capable PCAN Channel
// Channel: The handle of a PCAN Channel
// bitRateFD: The speed for the communication (FD bit rate string)
// Note:
// Bit rate string must follow the following construction rules:
//   - parameter and values must be separated by '='
//   - Couples of Parameter/value must be separated by ','
//   - Following Parameter must be filled out: f_clock, data_brp, data_sjw, data_tseg1, data_tseg2,
//     nom_brp, nom_sjw, nom_tseg1, nom_tseg2.
//   - Following Parameters are optional (not used yet): data_ssp_offset, nom_sam
//   - Example: f_clock=80000000,nom_brp=10,nom_tseg1=5,nom_tseg2=2,nom_sjw=1,data_brp=4,data_tseg1=7,data_tseg2=2,data_sjw=1
func InitializeFD(channel TPCANHandle, bitRateFD TPCANBitrateFD) (TPCANStatus, error) {
	return gopcan.APIInitializeFD(channel, bitRateFD)
}

// Uninitializes PCAN Channels initialized by CAN_Initialize
// Channel: The handle of a PCAN Channel
func Uninitialize(channel TPCANHandle) (TPCANStatus, error) {
	return gopcan.APIUninitialize(channel)
}

// Resets the receive and transmit queues of the PCAN Channel
// Channel: The handle of a PCAN Channel
func Reset(channel TPCANHandle) (TPCANStatus, error) {
	return gopcan.APIReset(channel)
}

// Gets the current status of a PCAN Channel
// Channel: The handle of a PCAN Channel
func GetStatus(channel TPCANHandle) (TPCANStatus, error) {
	return gopcan.APIGetStatus(channel)
}

// Reads a CAN message from the receive queue of a PCAN Channel
// Channel: The handle of a PCAN Channel
func Read(channel TPCANHandle) (TPCANStatus, TPCANMsg, TPCANTimestamp, error) {
	return gopcan.APIRead(channel)
}

// Reads a CAN message from the receive queue of a FD capable PCAN Channel
// Channel: The handle of a PCAN Channel
func ReadFD(channel TPCANHandle) (TPCANStatus, TPCANMsgFD, TPCANTimestampFD, error) {
	return gopcan.APIReadFD(channel)
}

// Transmits a CAN message
// Channel: The handle of a PCAN Channel
// msg: A Message struct with the message to be sent
func Write(channel TPCANHandle, msg TPCANMsg) (TPCANStatus, error) {
	return gopcan.APIWrite(channel, &msg)
}

// Transmits a CAN message over a FD capable PCAN Channel
// Channel: The handle of a PCAN Channel
// msgFD A MessageFD struct with the message to be sent
func WriteFD(channel TPCANHandle, msgFD TPCANMsgFD) (TPCANStatus, error) {
	return gopcan.APIWriteFD(channel, &msgFD)
}

// Configures the reception filter
// Channel: The handle of a PCAN Channel
// fromID: The lowest CAN ID to be received
// toID: The highest CAN ID to be received
// mode: Message type, Standard (11-bit identifier) or Extended (29-bit identifier)
func SetFilter(channel TPCANHandle, fromID TPCANMsgID, toID TPCANMsgID, mode TPCANMode) (TPCANStatus, error) {
	return channelBus(channel).SetFilter(fromID, toID, mode)
}

// Resets message filter set by SetFilter() function
func ResetFilter(channel TPCANHandle) (TPCANStatus, error) {
	return channelBus(channel).ResetFilter()
}

// Retrieves a PCAN Channel value using a defined parameter value type
// Channel: The handle of a PCAN Channel
// param: The TPCANParameter parameter to get
// Note: Parameters can be present or not according with the kind of Hardware (PCAN Channel) being used.
// If a parameter is not available, a PCAN_ERROR_ILLPARAMTYPE error will be returned
func GetParameter(channel TPCANHandle, param TPCANParameter) (TPCANStatus, TPCANParameterValue, error) {
	return channelBus(channel).GetParameter(param)
}

// Configures a PCAN Channel value using a defined parameter value type
// Channel: The handle of a PCAN Channel
// param: The TPCANParameter parameter to set
// value: Value of parameter
// Note: Parameters can be present or not according with the kind of Hardware (PCAN Channel) being used.
// If a parameter is not available, a PCAN_ERROR_ILLPARAMTYPE error will be returned
func SetParameter(channel TPCANHandle, param TPCANParameter, val TPCANParameterValue) (TPCANStatus, error) {
	return channelBus(channel).SetParameter(param, val)
}

// Retrieves a PCAN Channel value
// Channel: The handle of a PCAN Channel
// param: The TPCANParameter parameter to get
// Note: Parameters can be present or not according with the kind
// Note: Parameters can be present or not according with the kind of Hardware (PCAN Channel) being used.
// If a parameter is not available, a PCAN_ERROR_ILLPARAMTYPE error will be returned
func GetValue(channel TPCANHandle, param TPCANParameter, buffer unsafe.Pointer, bufferSize uint32) (TPCANStatus, error) {
	return gopcan.APIGetValue(channel, param, buffer, bufferSize)
}

// Configures a PCAN Channel value.
// Channel: The handle of a PCAN Channel
// param: The TPCANParameter parameter to set
// value: Value of parameter
// Note: Parameters can be present or not according with the kind of Hardware (PCAN Channel) being used.
// If a parameter is not available, a PCAN_ERROR_ILLPARAMTYPE error will be returned
func SetValue(channel TPCANHandle, param TPCANParameter, buffer unsafe.Pointer, bufferSize uint32) (TPCANStatus, error) {
	return gopcan.APISetValue(channel, param, buffer, bufferSize)
}

// Returns a descriptive text of a given TPCANStatus error code, in any desired language
// err: A TPCANStatus error code
// language: Indicates a 'Primary language ID'
func GetErrorText(status TPCANStatus, language TPCANLanguage) (TPCANStatus, [MAX_LENGHT_STRING_BUFFER]byte, error) {
	return gopcan.APIGetErrorText(status, language)
}

// Finds a PCAN-Basic Channel that matches with the given parameters
// parameters: A comma separated string contained pairs of parameter-name/value to be matched within a PCAN-Basic Channel
// foundChannels: Buffer for returning the PCAN-Basic Channel when found
func LookUpChannel(deviceType string, deviceID string, controllerNumber string, ipAdress string) (TPCANStatus, TPCANHandle, error) {
	return gopcan.LookUpChannel(deviceType, deviceID, controllerNumber, ipAdress)
}
