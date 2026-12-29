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
