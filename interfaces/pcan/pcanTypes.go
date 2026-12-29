package pcan

import gopcan "github.com/morgadow/gopcan/pcan"

// All types and constants of the PCAN driver are defined by the gopcan package

type (
	TPCANLanguage         = gopcan.TPCANLanguage         // Represents a language chosen for the error messages
	TPCANHandle           = gopcan.TPCANHandle           // Represents a PCAN hardware channel handle
	TPCANStatus           = gopcan.TPCANStatus           // Represents a PCAN status/error code
	TPCANDevice           = gopcan.TPCANDevice           // Represents a PCAN device
	TPCANParameter        = gopcan.TPCANParameter        // Represents a PCAN parameter to be read or set
	TPCANParameterValue   = gopcan.TPCANParameterValue   // Represents a PCAN parameter value
	TPCANFilterValue      = gopcan.TPCANFilterValue      // Represents a PCAN filter parameter value
	TPCANCHannelCondition = gopcan.TPCANCHannelCondition // Represents a PCAN channel condition value
	TPCANFunctionValue    = gopcan.TPCANFunctionValue    // Represents a PCAN function parameter value
	TPCANTraceFileValue   = gopcan.TPCANTraceFileValue   // Represents a PCAN trace file parameter value
	TPCANFeatureValue     = gopcan.TPCANFeatureValue     // Represents a PCAN feature parameter value
	TPCANStatusValue      = gopcan.TPCANStatusValue      // Represents a PCAN status parameter value
	TPCANMessageType      = gopcan.TPCANMessageType      // Represents the type of a PCAN message
	TPCANMode             = gopcan.TPCANMode             // Represents a PCAN filter mode
	TPCANBaudrate         = gopcan.TPCANBaudrate         // Represents a PCAN Baud rate register value (BTR0/BTR1 register values for the CAN controller)
	TPCANType             = gopcan.TPCANType             // Represents the type of PCAN hardware to be initialized
	TPCANLookupParameter  = gopcan.TPCANLookupParameter  // LookUp Parameters
	TPCANBRParameter      = gopcan.TPCANBRParameter      // Represents the configuration for a CAN bit rate (Example: f_clock=80000000,nom_brp=10,nom_tseg1=5,nom_tseg2=2,nom_sjw=1,data_brp=4,data_tseg1=7,data_tseg2=2,data_sjw=1)
	TPCANBitrateFD        = gopcan.TPCANBitrateFD        // Represents a PCAN-FD bit rate string
	TPCANMsgID            = gopcan.TPCANMsgID            // 11/29-bit message identifier
	TPCANTimestampFD      = gopcan.TPCANTimestampFD      // Represents a timestamp of a received PCAN FD message
)

const (
	MAX_LENGTH_HARDWARE_NAME     = gopcan.MAX_LENGTH_HARDWARE_NAME     // Maximum length of the name of a device: 32 characters + terminator
	MAX_LENGHT_STRING_BUFFER     = gopcan.MAX_LENGHT_STRING_BUFFER     // Maximum length of any string buffer sent or received from pcan dll
	MAX_LENGTH_VERSION_STRING    = gopcan.MAX_LENGTH_VERSION_STRING    // Maximum length of a version string: 255 characters + terminator
	MAX_TRACE_FILE_SIZE_ACCEPTED = gopcan.MAX_TRACE_FILE_SIZE_ACCEPTED // Maximum size of a trace file in MB
)
const (
	LENGTH_DATA_CAN_MESSAGE   = gopcan.LENGTH_DATA_CAN_MESSAGE   // maximum amount of bytes in an PCAN CAN message
	LENGTH_DATA_CANFD_MESSAGE = gopcan.LENGTH_DATA_CANFD_MESSAGE // maximum amount of bytes in can CAN FD message
)

// Represents a language chosen for the error messages
const (
	LanguageNeutral = gopcan.LanguageNeutral
	LanguageGerman  = gopcan.LanguageGerman
	LanguageEnglish = gopcan.LanguageEnglish
	LanguageItalian = gopcan.LanguageItalian
	LanguageSpanish = gopcan.LanguageSpanish
	LanguageFrench  = gopcan.LanguageFrench
)

// Represents a PCAN hardware channel handle
const (
	PCAN_NONEBUS = gopcan.PCAN_NONEBUS // Undefined/default value for a PCAN bus

	PCAN_ISABUS1 = gopcan.PCAN_ISABUS1 // PCAN-ISA interface, Channel 1
	PCAN_ISABUS2 = gopcan.PCAN_ISABUS2 // PCAN-ISA interface, Channel 2
	PCAN_ISABUS3 = gopcan.PCAN_ISABUS3 // PCAN-ISA interface, Channel 3
	PCAN_ISABUS4 = gopcan.PCAN_ISABUS4 // PCAN-ISA interface, Channel 4
	PCAN_ISABUS5 = gopcan.PCAN_ISABUS5 // PCAN-ISA interface, Channel 5
	PCAN_ISABUS6 = gopcan.PCAN_ISABUS6 // PCAN-ISA interface, Channel 6
	PCAN_ISABUS7 = gopcan.PCAN_ISABUS7 // PCAN-ISA interface, Channel 7
	PCAN_ISABUS8 = gopcan.PCAN_ISABUS8 // PCAN-ISA interface, Channel 8

	PCAN_DNGBUS1 = gopcan.PCAN_DNGBUS1 // PCAN-Dongle/LPT interface, Channel 1

	PCAN_PCIBUS1  = gopcan.PCAN_PCIBUS1  // PCAN-PCI interface, Channel 1
	PCAN_PCIBUS2  = gopcan.PCAN_PCIBUS2  // PCAN-PCI interface, Channel 2
	PCAN_PCIBUS3  = gopcan.PCAN_PCIBUS3  // PCAN-PCI interface, Channel 3
	PCAN_PCIBUS4  = gopcan.PCAN_PCIBUS4  // PCAN-PCI interface, Channel 4
	PCAN_PCIBUS5  = gopcan.PCAN_PCIBUS5  // PCAN-PCI interface, Channel 5
	PCAN_PCIBUS6  = gopcan.PCAN_PCIBUS6  // PCAN-PCI interface, Channel 6
	PCAN_PCIBUS7  = gopcan.PCAN_PCIBUS7  // PCAN-PCI interface, Channel 7
	PCAN_PCIBUS8  = gopcan.PCAN_PCIBUS8  // PCAN-PCI interface, Channel 8
	PCAN_PCIBUS9  = gopcan.PCAN_PCIBUS9  // PCAN-PCI interface, Channel 9
	PCAN_PCIBUS10 = gopcan.PCAN_PCIBUS10 // PCAN-PCI interface, Channel 10
	PCAN_PCIBUS11 = gopcan.PCAN_PCIBUS11 // PCAN-PCI interface, Channel 11
	PCAN_PCIBUS12 = gopcan.PCAN_PCIBUS12 // PCAN-PCI interface, Channel 12
	PCAN_PCIBUS13 = gopcan.PCAN_PCIBUS13 // PCAN-PCI interface, Channel 13
	PCAN_PCIBUS14 = gopcan.PCAN_PCIBUS14 // PCAN-PCI interface, Channel 14
	PCAN_PCIBUS15 = gopcan.PCAN_PCIBUS15 // PCAN-PCI interface, Channel 15
	PCAN_PCIBUS16 = gopcan.PCAN_PCIBUS16 // PCAN-PCI interface, Channel 16

	PCAN_USBBUS1  = gopcan.PCAN_USBBUS1  // PCAN-USB interface, Channel 1
	PCAN_USBBUS2  = gopcan.PCAN_USBBUS2  // PCAN-USB interface, Channel 2
	PCAN_USBBUS3  = gopcan.PCAN_USBBUS3  // PCAN-USB interface, Channel 3
	PCAN_USBBUS4  = gopcan.PCAN_USBBUS4  // PCAN-USB interface, Channel 4
	PCAN_USBBUS5  = gopcan.PCAN_USBBUS5  // PCAN-USB interface, Channel 5
	PCAN_USBBUS6  = gopcan.PCAN_USBBUS6  // PCAN-USB interface, Channel 6
	PCAN_USBBUS7  = gopcan.PCAN_USBBUS7  // PCAN-USB interface, Channel 7
	PCAN_USBBUS8  = gopcan.PCAN_USBBUS8  // PCAN-USB interface, Channel 8
	PCAN_USBBUS9  = gopcan.PCAN_USBBUS9  // PCAN-USB interface, Channel 9
	PCAN_USBBUS10 = gopcan.PCAN_USBBUS10 // PCAN-USB interface, Channel 10
	PCAN_USBBUS11 = gopcan.PCAN_USBBUS11 // PCAN-USB interface, Channel 11
	PCAN_USBBUS12 = gopcan.PCAN_USBBUS12 // PCAN-USB interface, Channel 12
	PCAN_USBBUS13 = gopcan.PCAN_USBBUS13 // PCAN-USB interface, Channel 13
	PCAN_USBBUS14 = gopcan.PCAN_USBBUS14 // PCAN-USB interface, Channel 14
	PCAN_USBBUS15 = gopcan.PCAN_USBBUS15 // PCAN-USB interface, Channel 15
	PCAN_USBBUS16 = gopcan.PCAN_USBBUS16 // PCAN-USB interface, Channel 16

	PCAN_PCCBUS1 = gopcan.PCAN_PCCBUS1 // PCAN-PC Card interface, Channel 1
	PCAN_PCCBUS2 = gopcan.PCAN_PCCBUS2 // PCAN-PC Card interface, Channel 2

	PCAN_LANBUS1  = gopcan.PCAN_LANBUS1  // PCAN-LAN interface, Channel 1
	PCAN_LANBUS2  = gopcan.PCAN_LANBUS2  // PCAN-LAN interface, Channel 2
	PCAN_LANBUS3  = gopcan.PCAN_LANBUS3  // PCAN-LAN interface, Channel 3
	PCAN_LANBUS4  = gopcan.PCAN_LANBUS4  // PCAN-LAN interface, Channel 4
	PCAN_LANBUS5  = gopcan.PCAN_LANBUS5  // PCAN-LAN interface, Channel 5
	PCAN_LANBUS6  = gopcan.PCAN_LANBUS6  // PCAN-LAN interface, Channel 6
	PCAN_LANBUS7  = gopcan.PCAN_LANBUS7  // PCAN-LAN interface, Channel 7
	PCAN_LANBUS8  = gopcan.PCAN_LANBUS8  // PCAN-LAN interface, Channel 8
	PCAN_LANBUS9  = gopcan.PCAN_LANBUS9  // PCAN-LAN interface, Channel 9
	PCAN_LANBUS10 = gopcan.PCAN_LANBUS10 // PCAN-LAN interface, Channel 10
	PCAN_LANBUS11 = gopcan.PCAN_LANBUS11 // PCAN-LAN interface, Channel 11
	PCAN_LANBUS12 = gopcan.PCAN_LANBUS12 // PCAN-LAN interface, Channel 12
	PCAN_LANBUS13 = gopcan.PCAN_LANBUS13 // PCAN-LAN interface, Channel 13
	PCAN_LANBUS14 = gopcan.PCAN_LANBUS14 // PCAN-LAN interface, Channel 14
	PCAN_LANBUS15 = gopcan.PCAN_LANBUS15 // PCAN-LAN interface, Channel 15
	PCAN_LANBUS16 = gopcan.PCAN_LANBUS16 // PCAN-LAN interface, Channel 16
)

// Represents a PCAN status/error code
const (
	PCAN_ERROR_OK           = gopcan.PCAN_ERROR_OK           // No error
	PCAN_ERROR_XMTFULL      = gopcan.PCAN_ERROR_XMTFULL      // Transmit buffer in CAN controller is full
	PCAN_ERROR_OVERRUN      = gopcan.PCAN_ERROR_OVERRUN      // CAN controller was read too late
	PCAN_ERROR_BUSLIGHT     = gopcan.PCAN_ERROR_BUSLIGHT     // Bus error: an error counter reached the 'light' limit
	PCAN_ERROR_BUSHEAVY     = gopcan.PCAN_ERROR_BUSHEAVY     // Bus error: an error counter reached the 'heavy' limit
	PCAN_ERROR_BUSWARNING   = gopcan.PCAN_ERROR_BUSWARNING   // Bus error: an error counter reached the 'warning' limit
	PCAN_ERROR_BUSPASSIVE   = gopcan.PCAN_ERROR_BUSPASSIVE   // Bus error: the CAN controller is error passive
	PCAN_ERROR_BUSOFF       = gopcan.PCAN_ERROR_BUSOFF       // Bus error: the CAN controller is in bus-off state
	PCAN_ERROR_ANYBUSERR    = gopcan.PCAN_ERROR_ANYBUSERR    // Mask for all bus errors
	PCAN_ERROR_QRCVEMPTY    = gopcan.PCAN_ERROR_QRCVEMPTY    // Receive queue is empty
	PCAN_ERROR_QOVERRUN     = gopcan.PCAN_ERROR_QOVERRUN     // Receive queue was read too late
	PCAN_ERROR_QXMTFULL     = gopcan.PCAN_ERROR_QXMTFULL     // Transmit queue is full
	PCAN_ERROR_REGTEST      = gopcan.PCAN_ERROR_REGTEST      // Test of the CAN controller hardware registers failed (no hardware found)
	PCAN_ERROR_NODRIVER     = gopcan.PCAN_ERROR_NODRIVER     // Driver not loaded
	PCAN_ERROR_HWINUSE      = gopcan.PCAN_ERROR_HWINUSE      // Hardware already in use by a Net
	PCAN_ERROR_NETINUSE     = gopcan.PCAN_ERROR_NETINUSE     // A Client is already connected to the Net
	PCAN_ERROR_ILLHW        = gopcan.PCAN_ERROR_ILLHW        // Hardware handle is invalid
	PCAN_ERROR_ILLNET       = gopcan.PCAN_ERROR_ILLNET       // Net handle is invalid
	PCAN_ERROR_ILLCLIENT    = gopcan.PCAN_ERROR_ILLCLIENT    // Client handle is invalid
	PCAN_ERROR_ILLHANDLE    = gopcan.PCAN_ERROR_ILLHANDLE    // Mask for all handle errors
	PCAN_ERROR_RESOURCE     = gopcan.PCAN_ERROR_RESOURCE     // Resource (FIFO, Client, timeout) cannot be created
	PCAN_ERROR_ILLPARAMTYPE = gopcan.PCAN_ERROR_ILLPARAMTYPE // Invalid parameter
	PCAN_ERROR_ILLPARAMVAL  = gopcan.PCAN_ERROR_ILLPARAMVAL  // Invalid parameter value
	PCAN_ERROR_UNKNOWN      = gopcan.PCAN_ERROR_UNKNOWN      // Unknown error
	PCAN_ERROR_ILLDATA      = gopcan.PCAN_ERROR_ILLDATA      // Invalid data, function, or action.
	PCAN_ERROR_ILLMODE      = gopcan.PCAN_ERROR_ILLMODE      // Driver object state is wrong for the attempted operation
	PCAN_ERROR_CAUTION      = gopcan.PCAN_ERROR_CAUTION      // An operation was successfully carried out, however, irregularities were registered
	PCAN_ERROR_INITIALIZE   = gopcan.PCAN_ERROR_INITIALIZE   // Channel is not initialized
	PCAN_ERROR_ILLOPERATION = gopcan.PCAN_ERROR_ILLOPERATION // Invalid operation
)

// Represents a PCAN device
const (
	PCAN_NONE    = gopcan.PCAN_NONE    // Undefined, unknown or not selected PCAN device value
	PCAN_PEAKCAN = gopcan.PCAN_PEAKCAN // PCAN Non-PnP devices. NOT USED WITHIN PCAN-Basic API
	PCAN_ISA     = gopcan.PCAN_ISA     // PCAN-ISA, PCAN-PC/104, and PCAN-PC/104-Plus
	PCAN_DNG     = gopcan.PCAN_DNG     // PCAN-Dongle
	PCAN_PCI     = gopcan.PCAN_PCI     // PCAN-PCI, PCAN-cPCI, PCAN-miniPCI, and PCAN-PCI Express
	PCAN_USB     = gopcan.PCAN_USB     // PCAN-USB and PCAN-USB Pro
	PCAN_PCC     = gopcan.PCAN_PCC     // PCAN-PC Card
	PCAN_VIRTUAL = gopcan.PCAN_VIRTUAL // PCAN Virtual hardware. NOT USED WITHIN PCAN-Basic API
	PCAN_LAN     = gopcan.PCAN_LAN     // PCAN Gateway devices
)

// Represents a PCAN parameter to be read or set
const (
	PCAN_DEVICE_ID                = gopcan.PCAN_DEVICE_ID                // Device identifier parameter
	PCAN_DEVICE_NUMBER            = gopcan.PCAN_DEVICE_NUMBER            // DEPRECATED parameter. Use PCAN_DEVICE_ID instead
	PCAN_5VOLTS_POWER             = gopcan.PCAN_5VOLTS_POWER             // 5-Volt power parameter
	PCAN_RECEIVE_EVENT            = gopcan.PCAN_RECEIVE_EVENT            // PCAN receive event handler parameter
	PCAN_MESSAGE_FILTER           = gopcan.PCAN_MESSAGE_FILTER           // PCAN message filter parameter
	PCAN_API_VERSION              = gopcan.PCAN_API_VERSION              // PCAN-Basic API version parameter
	PCAN_CHANNEL_VERSION          = gopcan.PCAN_CHANNEL_VERSION          // PCAN device channel version parameter
	PCAN_BUSOFF_AUTORESET         = gopcan.PCAN_BUSOFF_AUTORESET         // PCAN Reset-On-Busoff parameter
	PCAN_LISTEN_ONLY              = gopcan.PCAN_LISTEN_ONLY              // PCAN Listen-Only parameter
	PCAN_LOG_LOCATION             = gopcan.PCAN_LOG_LOCATION             // Directory path for log files
	PCAN_LOG_STATUS               = gopcan.PCAN_LOG_STATUS               // Debug-Log activation status
	PCAN_LOG_CONFIGURE            = gopcan.PCAN_LOG_CONFIGURE            // Configuration of the debugged information (LOG_FUNCTION_***)
	PCAN_LOG_TEXT                 = gopcan.PCAN_LOG_TEXT                 // Custom insertion of text into the log file
	PCAN_CHANNEL_CONDITION        = gopcan.PCAN_CHANNEL_CONDITION        // Availability status of a PCAN-Channel
	PCAN_HARDWARE_NAME            = gopcan.PCAN_HARDWARE_NAME            // PCAN hardware name parameter
	PCAN_RECEIVE_STATUS           = gopcan.PCAN_RECEIVE_STATUS           // Message reception status of a PCAN-Channel
	PCAN_CONTROLLER_NUMBER        = gopcan.PCAN_CONTROLLER_NUMBER        // CAN-Controller number of a PCAN-Channel
	PCAN_TRACE_LOCATION           = gopcan.PCAN_TRACE_LOCATION           // Directory path for PCAN trace files
	PCAN_TRACE_STATUS             = gopcan.PCAN_TRACE_STATUS             // CAN tracing activation status
	PCAN_TRACE_SIZE               = gopcan.PCAN_TRACE_SIZE               // Configuration of the maximum file size of a CAN trace
	PCAN_TRACE_CONFIGURE          = gopcan.PCAN_TRACE_CONFIGURE          // Configuration of the trace file storing mode (TRACE_FILE_***)
	PCAN_CHANNEL_IDENTIFYING      = gopcan.PCAN_CHANNEL_IDENTIFYING      // Physical identification of a USB based PCAN-Channel by blinking its associated LED
	PCAN_CHANNEL_FEATURES         = gopcan.PCAN_CHANNEL_FEATURES         // Capabilities of a PCAN device (FEATURE_***)
	PCAN_BITRATE_ADAPTING         = gopcan.PCAN_BITRATE_ADAPTING         // Using of an existing bit rate (PCAN-View connected to a channel)
	PCAN_BITRATE_INFO             = gopcan.PCAN_BITRATE_INFO             // Configured bit rate as Btr0Btr1 value
	PCAN_BITRATE_INFO_FD          = gopcan.PCAN_BITRATE_INFO_FD          // Configured bit rate as TPCANBitrateFD string
	PCAN_BUSSPEED_NOMINAL         = gopcan.PCAN_BUSSPEED_NOMINAL         // Configured nominal CAN Bus speed as Bits per seconds
	PCAN_BUSSPEED_DATA            = gopcan.PCAN_BUSSPEED_DATA            // Configured CAN data speed as Bits per seconds
	PCAN_IP_ADDRESS               = gopcan.PCAN_IP_ADDRESS               // Remote address of a LAN channel as string in IPv4 format
	PCAN_LAN_SERVICE_STATUS       = gopcan.PCAN_LAN_SERVICE_STATUS       // Status of the Virtual PCAN-Gateway Service
	PCAN_ALLOW_STATUS_FRAMES      = gopcan.PCAN_ALLOW_STATUS_FRAMES      // Status messages reception status within a PCAN-Channel
	PCAN_ALLOW_RTR_FRAMES         = gopcan.PCAN_ALLOW_RTR_FRAMES         // RTR messages reception status within a PCAN-Channel
	PCAN_ALLOW_ERROR_FRAMES       = gopcan.PCAN_ALLOW_ERROR_FRAMES       // Error messages reception status within a PCAN-Channel
	PCAN_INTERFRAME_DELAY         = gopcan.PCAN_INTERFRAME_DELAY         // Delay, in microseconds, between sending frames
	PCAN_ACCEPTANCE_FILTER_11BIT  = gopcan.PCAN_ACCEPTANCE_FILTER_11BIT  // Filter over code and mask patterns for 11-Bit messages
	PCAN_ACCEPTANCE_FILTER_29BIT  = gopcan.PCAN_ACCEPTANCE_FILTER_29BIT  // Filter over code and mask patterns for 29-Bit messages
	PCAN_IO_DIGITAL_CONFIGURATION = gopcan.PCAN_IO_DIGITAL_CONFIGURATION // Output mode of 32 digital I/O pin of a PCAN-USB Chip. 1: Output-Active 0 : Output Inactive
	PCAN_IO_DIGITAL_VALUE         = gopcan.PCAN_IO_DIGITAL_VALUE         // Value assigned to a 32 digital I/O pins of a PCAN-USB Chip
	PCAN_IO_DIGITAL_SET           = gopcan.PCAN_IO_DIGITAL_SET           // Value assigned to a 32 digital I/O pins of a PCAN-USB Chip - Multiple digital I/O pins to 1 = High
	PCAN_IO_DIGITAL_CLEAR         = gopcan.PCAN_IO_DIGITAL_CLEAR         // Clear multiple digital I/O pins to 0
	PCAN_IO_ANALOG_VALUE          = gopcan.PCAN_IO_ANALOG_VALUE          // Get value of a single analog input pin
	PCAN_FIRMWARE_VERSION         = gopcan.PCAN_FIRMWARE_VERSION         // Get the version of the firmware used by the device associated with a PCAN-Channel
	PCAN_ATTACHED_CHANNELS_COUNT  = gopcan.PCAN_ATTACHED_CHANNELS_COUNT  // Get the amount of PCAN channels attached to a system
	PCAN_ATTACHED_CHANNELS        = gopcan.PCAN_ATTACHED_CHANNELS        // Get information about PCAN channels attached to a system
	PCAN_ALLOW_ECHO_FRAMES        = gopcan.PCAN_ALLOW_ECHO_FRAMES        // Echo messages reception status within a PCAN-Channel
	PCAN_DEVICE_PART_NUMBER       = gopcan.PCAN_DEVICE_PART_NUMBER       // Get the part number associated to a device
)

// PCAN parameter values
const (
	PCAN_PARAMETER_OFF = gopcan.PCAN_PARAMETER_OFF // The PCAN parameter is not set (inactive)
	PCAN_PARAMETER_ON  = gopcan.PCAN_PARAMETER_ON  // The PCAN parameter is set (active)
)

const (
	PCAN_FILTER_CLOSE  = gopcan.PCAN_FILTER_CLOSE  // The PCAN filter is closed. No messages will be received
	PCAN_FILTER_OPEN   = gopcan.PCAN_FILTER_OPEN   // The PCAN filter is fully opened. All messages will be received
	PCAN_FILTER_CUSTOM = gopcan.PCAN_FILTER_CUSTOM // The PCAN filter is custom configured. Only registered messages will be received
)

const (
	PCAN_CHANNEL_UNAVAILABLE = gopcan.PCAN_CHANNEL_UNAVAILABLE // The PCAN-Channel handle is illegal, or its associated hardware is not available
	PCAN_CHANNEL_AVAILABLE   = gopcan.PCAN_CHANNEL_AVAILABLE   // The PCAN-Channel handle is available to be connected (Plug&Play Hardware: it means furthermore that the hardware is plugged-in)
	PCAN_CHANNEL_OCCUPIED    = gopcan.PCAN_CHANNEL_OCCUPIED    // The PCAN-Channel handle is valid, and is already being used
	PCAN_CHANNEL_PCANVIEW    = gopcan.PCAN_CHANNEL_PCANVIEW    // The PCAN-Channel handle is already being used by a PCAN-View application, but is available to connect
)

const (
	LOG_FUNCTION_DEFAULT    = gopcan.LOG_FUNCTION_DEFAULT    // Logs system exceptions / errors
	LOG_FUNCTION_ENTRY      = gopcan.LOG_FUNCTION_ENTRY      // Logs the entries to the PCAN-Basic API functions
	LOG_FUNCTION_PARAMETERS = gopcan.LOG_FUNCTION_PARAMETERS // Logs the parameters passed to the PCAN-Basic API functions
	LOG_FUNCTION_LEAVE      = gopcan.LOG_FUNCTION_LEAVE      // Logs the exits from the PCAN-Basic API functions
	LOG_FUNCTION_WRITE      = gopcan.LOG_FUNCTION_WRITE      // Logs the CAN messages passed to the CAN_Write function
	LOG_FUNCTION_READ       = gopcan.LOG_FUNCTION_READ       // Logs the CAN messages received within the CAN_Read function
	LOG_FUNCTION_ALL        = gopcan.LOG_FUNCTION_ALL        // Logs all possible information within the PCAN-Basic API functions
)

const (
	TRACE_FILE_SINGLE    = gopcan.TRACE_FILE_SINGLE    // A single file is written until it size reaches PAN_TRACE_SIZE
	TRACE_FILE_SEGMENTED = gopcan.TRACE_FILE_SEGMENTED // Traced data is distributed in several files with size PAN_TRACE_SIZE
	TRACE_FILE_DATE      = gopcan.TRACE_FILE_DATE      // Includes the date into the name of the trace file
	TRACE_FILE_TIME      = gopcan.TRACE_FILE_TIME      // Includes the start time into the name of the trace file
	TRACE_FILE_OVERWRITE = gopcan.TRACE_FILE_OVERWRITE // Causes the overwriting of available traces (same name)
)

const (
	FEATURE_FD_CAPABLE    = gopcan.FEATURE_FD_CAPABLE    // Device supports flexible data-rate (CAN-FD)
	FEATURE_DELAY_CAPABLE = gopcan.FEATURE_DELAY_CAPABLE // Device supports a delay between sending frames (FPGA based USB devices)
	FEATURE_IO_CAPABLE    = gopcan.FEATURE_IO_CAPABLE    // Device supports I/O functionality for electronic circuits (USB-Chip devices)
)

const (
	SERVICE_STATUS_STOPPED = gopcan.SERVICE_STATUS_STOPPED // The service is not running
	SERVICE_STATUS_RUNNING = gopcan.SERVICE_STATUS_RUNNING // The service is running
)

// Represents the type of a PCAN message
const (
	PCAN_MESSAGE_STANDARD = gopcan.PCAN_MESSAGE_STANDARD // The PCAN message is a CAN Standard Frame (11-bit identifier)
	PCAN_MESSAGE_RTR      = gopcan.PCAN_MESSAGE_RTR      // The PCAN message is a CAN Remote-Transfer-Request Frame
	PCAN_MESSAGE_EXTENDED = gopcan.PCAN_MESSAGE_EXTENDED // The PCAN message is a CAN Extended Frame (29-bit identifier)
	PCAN_MESSAGE_FD       = gopcan.PCAN_MESSAGE_FD       // The PCAN message represents a FD frame in terms of CiA Specs
	PCAN_MESSAGE_BRS      = gopcan.PCAN_MESSAGE_BRS      // The PCAN message represents a FD bit rate switch (CAN data at a higher bit rate)
	PCAN_MESSAGE_ESI      = gopcan.PCAN_MESSAGE_ESI      // The PCAN message represents a FD error state indicator(CAN FD transmitter was error active)
	PCAN_MESSAGE_ECHO     = gopcan.PCAN_MESSAGE_ECHO     // The PCAN message represents an echo CAN Frame. This message is set if PCAN_PARAMETER_ALLOW_ECHO is enabled and a sent message is read back
	PCAN_MESSAGE_ERRFRAME = gopcan.PCAN_MESSAGE_ERRFRAME // The PCAN message represents an error frame
	PCAN_MESSAGE_STATUS   = gopcan.PCAN_MESSAGE_STATUS   // The PCAN message represents a PCAN status message
)

// Represents a PCAN filter mode
const (
	PCAN_MODE_STANDARD = gopcan.PCAN_MODE_STANDARD // Mode is Standard (11-bit identifier)
	PCAN_MODE_EXTENDED = gopcan.PCAN_MODE_EXTENDED // Mode is Extended (29-bit identifier)
)

// Represents a PCAN Baud rate register value (BTR0/BTR1 register values for the CAN controller)
const (
	PCAN_BAUD_1M   = gopcan.PCAN_BAUD_1M   // 1 MBit/s
	PCAN_BAUD_800K = gopcan.PCAN_BAUD_800K // 800 KBit/s
	PCAN_BAUD_500K = gopcan.PCAN_BAUD_500K // 500 kBit/s
	PCAN_BAUD_250K = gopcan.PCAN_BAUD_250K // 250 kBit/s
	PCAN_BAUD_125K = gopcan.PCAN_BAUD_125K // 125 kBit/s
	PCAN_BAUD_100K = gopcan.PCAN_BAUD_100K // 100 kBit/s
	PCAN_BAUD_95K  = gopcan.PCAN_BAUD_95K  // 95,238 KBit/s
	PCAN_BAUD_83K  = gopcan.PCAN_BAUD_83K  // 83,333 KBit/s
	PCAN_BAUD_50K  = gopcan.PCAN_BAUD_50K  // 50 kBit/s
	PCAN_BAUD_47K  = gopcan.PCAN_BAUD_47K  // 47,619 KBit/s
	PCAN_BAUD_33K  = gopcan.PCAN_BAUD_33K  // 33,333 KBit/s
	PCAN_BAUD_20K  = gopcan.PCAN_BAUD_20K  // 20 kBit/s
	PCAN_BAUD_10K  = gopcan.PCAN_BAUD_10K  // 10 kBit/s
	PCAN_BAUD_5K   = gopcan.PCAN_BAUD_5K   // 5 kBit/s
)

// Represents the type of PCAN (Non-PnP) hardware to be initialized
const (
	PCAN_TYPE_ISA         = gopcan.PCAN_TYPE_ISA         // PCAN-ISA 82C200
	PCAN_TYPE_ISA_SJA     = gopcan.PCAN_TYPE_ISA_SJA     // PCAN-ISA SJA1000
	PCAN_TYPE_ISA_PHYTEC  = gopcan.PCAN_TYPE_ISA_PHYTEC  // PHYTEC ISA
	PCAN_TYPE_DNG         = gopcan.PCAN_TYPE_DNG         // PCAN-Dongle 82C200
	PCAN_TYPE_DNG_EPP     = gopcan.PCAN_TYPE_DNG_EPP     // PCAN-Dongle EPP 82C200
	PCAN_TYPE_DNG_SJA     = gopcan.PCAN_TYPE_DNG_SJA     // PCAN-Dongle SJA1000
	PCAN_TYPE_DNG_SJA_EPP = gopcan.PCAN_TYPE_DNG_SJA_EPP // PCAN-Dongle EPP SJA1000
)

// LookUp Parameters
const (
	LOOKUP_DEVICE_TYPE       = gopcan.LOOKUP_DEVICE_TYPE       // Lookup channel by Device type (see PCAN devices e.g. PCAN_USB)
	LOOKUP_DEVICE_ID         = gopcan.LOOKUP_DEVICE_ID         // Lookup channel by device id
	LOOKUP_CONTROLLER_NUMBER = gopcan.LOOKUP_CONTROLLER_NUMBER // Lookup channel by CAN controller 0-based index
	LOOKUP_IP_ADDRESS        = gopcan.LOOKUP_IP_ADDRESS        // Lookup channel by IP address (LAN channels only)
)

// Represents the configuration for a CAN bit rate
// Note:
//   - Each parameter and its value must be separated with a '='.
//   - Each pair of parameter/value must be separated using ','.
//
// Example:
//
//	f_clock=80000000,nom_brp=10,nom_tseg1=5,nom_tseg2=2,nom_sjw=1,data_brp=4,data_tseg1=7,data_tseg2=2,data_sjw=1
const (
	PCAN_BR_CLOCK       = gopcan.PCAN_BR_CLOCK
	PCAN_BR_CLOCK_MHZ   = gopcan.PCAN_BR_CLOCK_MHZ
	PCAN_BR_NOM_BRP     = gopcan.PCAN_BR_NOM_BRP
	PCAN_BR_NOM_TSEG1   = gopcan.PCAN_BR_NOM_TSEG1
	PCAN_BR_NOM_TSEG2   = gopcan.PCAN_BR_NOM_TSEG2
	PCAN_BR_NOM_SJW     = gopcan.PCAN_BR_NOM_SJW
	PCAN_BR_NOM_SAMPLE  = gopcan.PCAN_BR_NOM_SAMPLE
	PCAN_BR_DATA_BRP    = gopcan.PCAN_BR_DATA_BRP
	PCAN_BR_DATA_TSEG1  = gopcan.PCAN_BR_DATA_TSEG1
	PCAN_BR_DATA_TSEG2  = gopcan.PCAN_BR_DATA_TSEG2
	PCAN_BR_DATA_SJW    = gopcan.PCAN_BR_DATA_SJW
	PCAN_BR_DATA_SAMPLE = gopcan.PCAN_BR_DATA_SAMPLE
)

type (
	TPCANMsg                = gopcan.TPCANMsg                // Represents a PCAN message
	TPCANTimestamp          = gopcan.TPCANTimestamp          // Represents a timestamp of a received PCAN message
	TPCANMsgFD              = gopcan.TPCANMsgFD              // Represents a PCAN message from a FD capable hardware
	TPCANChannelInformation = gopcan.TPCANChannelInformation // Describes an available PCAN channel
)
