# Changelog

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
  - New API, see [Migration from v1](README.md#migration-from-v1). v1 is not maintained anymore
  - Added `Recv` with context, `AddFilter`, status frames and errors which are common for all manufacturers
  - `State` returns the error state of the CAN controller
  - Added CAN FD (experimental, not tested with hardware yet)
  - Functions of the PCAN driver are only provided by gopcan
  - Requires Go 1.26
