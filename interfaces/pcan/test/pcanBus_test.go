//go:build hardware

package test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/morgadow/gocan"
	"github.com/morgadow/gocan/factory"
	"github.com/morgadow/gocan/interfaces/pcan"
)

func TestFactory(t *testing.T) {
	requireFree(t)
	if channels := factory.ListAllChannels()["pcan"]; len(channels) == 0 {
		t.Error("no channels found")
	}
	bus, err := factory.CreateBus(&gocan.Config{BusType: "pcan", Channel: testChannel, BaudRate: 500000})
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Shutdown(); err != nil {
		t.Error(err)
	}
}

func TestShutdown(t *testing.T) {
	bus := openBus(t, nil)
	if cond, err := bus.ChannelCondition(); err != nil || cond != gocan.Occupied {
		t.Errorf("open: condition %v, %v", cond, err)
	}
	for i := 0; i < 2; i++ {
		if err := bus.Shutdown(); err != nil {
			t.Errorf("shutdown %d: %v", i+1, err)
		}
	}
	if cond, err := bus.ChannelCondition(); err != nil || cond != gocan.Available {
		t.Errorf("closed: condition %v, %v", cond, err)
	}
	if msg, err := bus.Recv(100); msg != nil || err == nil {
		t.Errorf("Recv on closed bus: got %v, %v", msg, err)
	}
	if msgs, err := bus.ReadBuffer(0); len(msgs) != 0 || err == nil {
		t.Errorf("ReadBuffer on closed bus: got %v, %v", msgs, err)
	}
}

func TestShutdownWakesReader(t *testing.T) {
	bus := openBus(t, nil)
	result := make(chan error, 1)
	go func() {
		for {
			if msg, err := bus.Recv(-1); msg == nil {
				result <- err
				return
			}
		}
	}()
	time.Sleep(200 * time.Millisecond)
	if err := bus.Shutdown(); err != nil {
		t.Error(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Error("no error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Recv is still waiting")
	}
}

// Without a second node the message is not acknowledged and the driver reports the state of the bus,
// with one the echo of the message is received
func TestRecvStatusOrEcho(t *testing.T) {
	bus := openBus(t, func(cfg *gocan.Config) { cfg.RecvStatusFrames, cfg.RecvEchoFrames = true, true })
	if err := bus.Send(&gocan.Message{ID: 0x123, Data: []byte{1, 2}}); err != nil {
		t.Fatal(err)
	}
	msg, err := bus.Recv(1000)
	if msg == nil || err != nil {
		t.Fatalf("got %v, %v", msg, err)
	}
	if msg.TimeStampMicros == 0 || msg.TimeStampMicros/1000000 != msg.TimeStamp {
		t.Errorf("wrong timestamps: %+v", msg)
	}
}

func TestStatusFramesDeactivated(t *testing.T) {
	bus := openBus(t, nil)
	if err := bus.Send(&gocan.Message{ID: 0x123}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); {
		if msg, err := bus.Recv(100); err != nil || (msg != nil && msg.Type == gocan.ErrorFrame) {
			t.Fatalf("got %+v, %v", msg, err)
		}
	}
}

func TestPassive(t *testing.T) {
	bus := openBus(t, func(cfg *gocan.Config) { cfg.BusState = gocan.PASSIVE })
	status, val, err := pcan.GetParameter(testHandle, pcan.PCAN_LISTEN_ONLY)
	requireOK(t, "GetParameter", status, err)
	if val != pcan.PCAN_PARAMETER_ON {
		t.Error("listen-only mode is not active")
	}
	if err := bus.Send(&gocan.Message{ID: 0x123}); err == nil {
		t.Error("sending is possible")
	}
}

func TestTrace(t *testing.T) {
	bus := openBus(t, nil)
	dir := filepath.Join(t.TempDir(), "Prüfstand")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := bus.TraceStart(dir, 100); err != nil {
		t.Fatal(err)
	}
	_, _ = bus.Recv(100)
	if err := bus.TraceStop(); err != nil {
		t.Error(err)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*.trc")); len(files) != 1 {
		t.Errorf("got files %q", files)
	}
}

// receiveFor returns all messages which were received during the duration
func receiveFor(t *testing.T, bus gocan.Bus, duration time.Duration) []gocan.Message {
	t.Helper()
	var msgs []gocan.Message
	for end := time.Now().Add(duration); time.Now().Before(end); {
		msg, err := bus.Recv(100)
		if err != nil {
			t.Fatal(err)
		}
		if msg != nil {
			msgs = append(msgs, *msg)
		}
	}
	return msgs
}

func TestReceiveFromNode(t *testing.T) {
	requireNode(t)
	for name, state := range map[string]gocan.BusState{"active": gocan.ACTIVE, "passive": gocan.PASSIVE} {
		t.Run(name, func(t *testing.T) {
			bus := openBus(t, func(cfg *gocan.Config) { cfg.BusState = state })

			const cycle = 100 * 1000 // µs
			first, last, count := map[string]uint64{}, map[string]uint64{}, map[string]int{}
			for _, msg := range receiveFor(t, bus, 3*time.Second) {
				if msg.Type != gocan.DataFrame || (msg.ID != 0x123 && msg.ID != 0x321) {
					continue
				}
				if string(msg.Data) != "\x01\x02\x03\x04\x05\x06\x07\x08" || msg.DLC != 8 {
					t.Errorf("wrong data: %+v", msg)
				}
				key := map[bool]string{false: "11 bit", true: "29 bit"}[msg.IsExtended]
				if msg.ID == 0x321 {
					key += " 0x321"
				}
				if count[key] == 0 {
					first[key] = msg.TimeStampMicros
				}
				last[key] = msg.TimeStampMicros
				count[key]++
			}
			if len(count) != 4 {
				t.Fatalf("expected 4 different messages, got %v", count)
			}
			for key, n := range count {
				if average := float64(last[key]-first[key]) / float64(n-1); average < cycle*0.95 || average > cycle*1.05 {
					t.Errorf("%s: %d messages with a cycle of %.0f µs", key, n, average)
				}
			}
		})
	}
}

func TestFilterFromNode(t *testing.T) {
	requireNode(t)
	bus := openBus(t, nil)
	for _, extended := range []bool{false, true} {
		mode := pcan.PCAN_MODE_STANDARD
		if extended {
			mode = pcan.PCAN_MODE_EXTENDED
		}
		if err := bus.SetFilter(0x100, 0x200, uint8(mode)); err != nil {
			t.Fatal(err)
		}
		if err := bus.Reset(); err != nil { // remove messages received before
			t.Fatal(err)
		}
		msgs := receiveFor(t, bus, time.Second)
		if len(msgs) == 0 {
			t.Errorf("extended %v: no messages", extended)
		}
		for _, msg := range msgs {
			if msg.IsExtended != extended || msg.ID < 0x100 || msg.ID > 0x200 {
				t.Errorf("extended %v: message was not filtered: %+v", extended, msg)
			}
		}
	}
}
