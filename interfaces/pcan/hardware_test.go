//go:build hardware

package pcan_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/morgadow/gocan/v2"
	"github.com/morgadow/gocan/v2/factory"
	"github.com/morgadow/gocan/v2/interfaces/pcan"
	gopcan "github.com/morgadow/gopcan/v2/pcan"
)

// The hardware tests need a free PCAN-USB adapter on PCAN_USBBUS1 and are started with:
//
//	go test -tags hardware ./interfaces/pcan
//
// Tests which transfer messages need a second channel, connected to the same terminated bus without other nodes. It is
// selected by the environment variable GOCAN_TEST_PEER, eg. PCAN_USBBUS2. CAN FD messages are only transferred if both
// channels support CAN FD.
const (
	testChannel = "PCAN_USBBUS1"
	peerEnv     = "GOCAN_TEST_PEER"
)

// 500 kBit/s and 2 MBit/s, both with a sample point of 80 %
var timingFD = gocan.FDTiming{
	Clock:   80_000_000,
	Nominal: gocan.BitTiming{Prescaler: 2, TSeg1: 63, TSeg2: 16, SJW: 16},
	Data:    gocan.BitTiming{Prescaler: 2, TSeg1: 15, TSeg2: 4, SJW: 4},
}

func channelInfo(t *testing.T, channel string) gocan.ChannelInfo {
	t.Helper()
	infos, err := factory.Channels()
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range infos {
		if info.Channel == channel {
			return info
		}
	}
	t.Fatalf("%s not found in %+v", channel, infos)
	return gocan.ChannelInfo{}
}

func openBus(t *testing.T, channel string, cfg gocan.Config) gocan.Bus {
	t.Helper()
	if info := channelInfo(t, channel); info.Condition != gocan.Available {
		t.Fatalf("channel is not free: %+v", info)
	}
	cfg.BusType, cfg.Channel = "pcan", channel
	if cfg.FD == nil {
		cfg.BaudRate = 500000
	}
	bus, err := factory.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bus.Close() })
	return bus
}

func peerChannel(t *testing.T) string {
	t.Helper()
	channel := os.Getenv(peerEnv)
	if channel == "" {
		t.Skipf("needs a second channel on the bus, set %s", peerEnv)
	}
	return channel
}

func send(t *testing.T, bus gocan.Bus, msgs ...gocan.Message) {
	t.Helper()
	for _, msg := range msgs {
		if err := bus.Send(msg); err != nil {
			t.Fatalf("message 0x%X: %v", msg.ID, err)
		}
	}
}

func expectMessage(t *testing.T, bus gocan.Bus, want gocan.Message) {
	t.Helper()
	got, err := bus.RecvTimeout(time.Second)
	if err != nil {
		t.Errorf("message 0x%X: %v", want.ID, err)
		return
	}
	if got.ID != want.ID || got.Type != want.Type || !bytes.Equal(got.Data, want.Data) || got.IsExtended != want.IsExtended ||
		got.IsFD != want.IsFD || got.BitRateSwitch != want.BitRateSwitch || got.IsEcho || got.Timestamp == 0 {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if want.Type == gocan.RemoteFrame && got.DLC != want.DLC {
		t.Errorf("got DLC %d, want %d", got.DLC, want.DLC)
	}
}

func expectNoMessage(t *testing.T, bus gocan.Bus) {
	t.Helper()
	if msg, err := bus.RecvTimeout(200 * time.Millisecond); !errors.Is(err, gocan.ErrTimeout) {
		t.Errorf("got %+v, %v", msg, err)
	}
}

// transfer sends all messages in both directions
func transfer(t *testing.T, a, b gocan.Bus, msgs []gocan.Message) {
	t.Helper()
	for _, msg := range msgs {
		send(t, a, msg)
		expectMessage(t, b, msg)
		send(t, b, msg)
		expectMessage(t, a, msg)
	}
}

func TestHardwareOpenAndClose(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{})
	if state, err := bus.State(); err != nil || state != gocan.ErrorActive {
		t.Errorf("got %v, %v", state, err)
	}
	if err := bus.Reset(); err != nil {
		t.Error(err)
	}
	if info := channelInfo(t, testChannel); info.Condition != gocan.Occupied || info.BusType != "pcan" || info.Name == "" {
		t.Errorf("got %+v", info)
	}
	for range 2 {
		if err := bus.Close(); err != nil {
			t.Error(err)
		}
	}
	if info := channelInfo(t, testChannel); info.Condition != gocan.Available {
		t.Errorf("got %+v", info)
	}
	if _, err := bus.RecvTimeout(0); !errors.Is(err, gocan.ErrClosed) {
		t.Errorf("got %v", err)
	}
	if _, err := bus.State(); !errors.Is(err, gocan.ErrClosed) {
		t.Errorf("got %v", err)
	}
}

func TestHardwareCloseWakesReader(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{})
	result := make(chan error, 1)
	go func() {
		_, err := bus.Recv(t.Context())
		result <- err
	}()
	time.Sleep(200 * time.Millisecond)
	if err := bus.Close(); err != nil {
		t.Error(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, gocan.ErrClosed) {
			t.Errorf("got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reader is still waiting")
	}
}

// Without a second node the message is not acknowledged and the driver reports the state of the bus, with one the echo
// of the message is received
func TestHardwareStatusOrEcho(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{RecvStatusFrames: true, RecvEchoFrames: true})
	send(t, bus, gocan.Message{ID: 0x123, Data: []byte{1, 2}})
	msg, err := bus.RecvTimeout(time.Second)
	if err != nil || (msg.Type != gocan.StatusFrame && !msg.IsEcho) || msg.Channel != testChannel || msg.Timestamp == 0 {
		t.Errorf("got %+v, %v", msg, err)
	}
}

func TestHardwareStatusFramesAreOffByDefault(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{})
	send(t, bus, gocan.Message{ID: 0x123})
	expectNoMessage(t, bus)
}

func TestHardwareListenOnly(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{ListenOnly: true})
	if err := bus.Send(gocan.Message{ID: 0x123}); !errors.Is(err, gocan.ErrListenOnly) {
		t.Errorf("got %v", err)
	}
	if val, err := bus.(*pcan.Bus).Driver().GetParameter(gopcan.PCAN_LISTEN_ONLY); err != nil || val != gopcan.PCAN_PARAMETER_ON {
		t.Errorf("got %d, %v", val, err)
	}
}

func TestHardwareFilterState(t *testing.T) {
	bus := openBus(t, testChannel, gocan.Config{})
	expect := func(want uint32) {
		t.Helper()
		if got, err := bus.(*pcan.Bus).Driver().GetParameter(gopcan.PCAN_MESSAGE_FILTER); err != nil || got != want {
			t.Errorf("got %d, %v, want %d", got, err, want)
		}
	}
	if err := errors.Join(bus.SetFilter(0x100, 0x200, false), bus.AddFilter(0x100, 0x200, true)); err != nil {
		t.Error(err)
	}
	expect(gopcan.PCAN_FILTER_CUSTOM)
	if err := bus.ResetFilter(); err != nil {
		t.Error(err)
	}
	expect(gopcan.PCAN_FILTER_OPEN)
}

func TestHardwareTrace(t *testing.T) {
	tracer := openBus(t, testChannel, gocan.Config{}).(gocan.Tracer)
	dir := t.TempDir()
	if err := tracer.StartTrace(dir, 100); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if err := tracer.StopTrace(); err != nil {
		t.Error(err)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*.trc")); len(files) != 1 {
		t.Errorf("got files %q", files)
	}
}

// messages which can be transferred by all channels
var classicMessages = []gocan.Message{
	{ID: 0x123, Data: []byte{1, 2, 3, 4, 5, 6, 7, 8}},
	{ID: 0x7FF},
	{ID: 0x1FFFFFFF, IsExtended: true, Data: []byte{1, 2}},
	{ID: 0x100, Type: gocan.RemoteFrame, DLC: 4},
	{ID: 0x100, IsExtended: true, Type: gocan.RemoteFrame, DLC: 8},
}

func TestPeerTransfer(t *testing.T) {
	peer := openBus(t, peerChannel(t), gocan.Config{RecvRTRFrames: true})
	bus := openBus(t, testChannel, gocan.Config{RecvRTRFrames: true})
	transfer(t, bus, peer, classicMessages)
}

func TestPeerRecvAll(t *testing.T) {
	peer := openBus(t, peerChannel(t), gocan.Config{})
	bus := openBus(t, testChannel, gocan.Config{})
	const count = 50
	for i := range count {
		send(t, peer, gocan.Message{ID: uint32(i)})
	}
	time.Sleep(200 * time.Millisecond)
	if msgs, err := bus.RecvAll(0); err != nil || len(msgs) != count {
		t.Errorf("got %d messages, %v", len(msgs), err)
	}
}

func TestPeerFilter(t *testing.T) {
	peer := openBus(t, peerChannel(t), gocan.Config{})
	bus := openBus(t, testChannel, gocan.Config{})
	standard := gocan.Message{ID: 0x100, Data: []byte{1}}
	other := gocan.Message{ID: 0x6FF, Data: []byte{2}}
	extended := gocan.Message{ID: 0x12345, IsExtended: true, Data: []byte{3}}
	if err := errors.Join(bus.SetFilter(0x100, 0x10F, false), bus.AddFilter(0x12345, 0x12345, true)); err != nil {
		t.Fatal(err)
	}
	send(t, peer, other, standard, extended)
	expectMessage(t, bus, standard)
	expectMessage(t, bus, extended)
	expectNoMessage(t, bus)
}

func TestPeerFDClassicMessages(t *testing.T) {
	fd, other := peerChannel(t), testChannel
	if !channelInfo(t, fd).SupportsFD {
		fd, other = other, fd
	}
	if !channelInfo(t, fd).SupportsFD {
		t.Skip("needs a channel with CAN FD support")
	}
	busFD := openBus(t, fd, gocan.Config{FD: &timingFD, RecvRTRFrames: true})
	bus := openBus(t, other, gocan.Config{RecvRTRFrames: true})
	transfer(t, busFD, bus, classicMessages)
}

func TestPeerFDTransfer(t *testing.T) {
	peer := peerChannel(t)
	if !channelInfo(t, peer).SupportsFD || !channelInfo(t, testChannel).SupportsFD {
		t.Skip("needs two channels with CAN FD support")
	}
	var msgs []gocan.Message
	for _, length := range []int{0, 8, 12, 64} {
		data := bytes.Repeat([]byte{0xA5}, length)
		msgs = append(msgs,
			gocan.Message{ID: 0x123, IsFD: true, Data: data},
			gocan.Message{ID: 0x123, IsFD: true, BitRateSwitch: true, Data: data},
			gocan.Message{ID: 0x12345, IsExtended: true, IsFD: true, BitRateSwitch: true, Data: data})
	}
	transfer(t, openBus(t, testChannel, gocan.Config{FD: &timingFD}), openBus(t, peer, gocan.Config{FD: &timingFD}), msgs)
}
