package main

import (
	"fmt"
	"log"

	"github.com/morgadow/gocan"
	"github.com/morgadow/gocan/factory"
	"github.com/morgadow/gocan/interfaces/pcan"
)

func main() {

	// list all available channels
	for busType, channels := range factory.ListAllChannels() {
		fmt.Printf("Available channels for bustype '%v': %v\n", busType, channels)
	}

	// connect to new channel
	cfg := gocan.Config{BusType: "pcan", Channel: "PCAN_USBBUS1", BaudRate: 500000, BusState: gocan.ACTIVE}
	canbus, err := factory.CreateBus(&cfg)
	if err != nil {
		log.Fatalf("Error creating can connection: %v", err)
	}
	defer canbus.Shutdown()

	// send a standard message
	err = canbus.Send(&gocan.Message{ID: 0x123, Data: []byte{1, 2, 3, 4, 5, 6, 7, 8}})
	if err != nil {
		fmt.Printf("Error sending message: %v\n", err)
	}

	// send an extended message
	err = canbus.Send(&gocan.Message{ID: 0x12345, Data: []byte{0x55, 0x55}, IsExtended: true})
	if err != nil {
		fmt.Printf("Error sending message: %v\n", err)
	}

	// only receive extended messages with an ID from 0x100 to 0x200
	err = canbus.SetFilter(0x100, 0x200, uint8(pcan.PCAN_MODE_EXTENDED))
	if err != nil {
		fmt.Printf("Error setting filter: %v\n", err)
	}

	// read a message with timeout (only receives one if another device is sending)
	msg, err := canbus.Recv(500)
	switch {
	case err != nil:
		fmt.Printf("Error reading message: %v\n", err)
	case msg != nil:
		fmt.Printf("Received message with ID 0x%X and data %v at %v µs\n", uint32(msg.ID), msg.Data, msg.TimeStampMicros)
	default:
		fmt.Println("Did not receive a message during timeout of 500 ms")
	}

	// check the state of the bus, eg. if nobody acknowledges the sent messages
	ok, err := canbus.StatusIsOkay()
	fmt.Printf("Bus okay: %v, error: %v\n", ok, err)
}
