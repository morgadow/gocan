package pcan

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/morgadow/gocan"
)

type readResult struct {
	status TPCANStatus
	msg    *TPCANMsg
	err    error
}

// fakeDevice returns the given results one after another, afterwards the last one again or an empty queue
type fakeDevice struct {
	results []readResult
	repeat  bool

	onSet    func(param TPCANParameter) TPCANStatus
	params   map[TPCANParameter]TPCANParameterValue
	written  []TPCANMsg
	resets   int
	closings int
}

func (f *fakeDevice) SetParameter(param TPCANParameter, val TPCANParameterValue) (TPCANStatus, error) {
	if f.params == nil {
		f.params = map[TPCANParameter]TPCANParameterValue{}
	}
	f.params[param] = val
	if f.onSet != nil {
		return f.onSet(param), nil
	}
	return PCAN_ERROR_OK, nil
}

func (f *fakeDevice) Reset() (TPCANStatus, error) { f.resets++; return PCAN_ERROR_OK, nil }

func (f *fakeDevice) ReadWithTimeout(timeout int) (TPCANStatus, *TPCANMsg, *TPCANTimestamp, error) {
	if len(f.results) == 0 {
		time.Sleep(time.Duration(max(timeout, 0)) * time.Millisecond)
		return PCAN_ERROR_QRCVEMPTY, nil, nil, nil
	}
	r := f.results[0]
	if !f.repeat {
		f.results = f.results[1:]
	}
	return r.status, r.msg, &TPCANTimestamp{}, r.err
}

func (f *fakeDevice) Write(msg *TPCANMsg) (TPCANStatus, error) {
	f.written = append(f.written, *msg)
	return PCAN_ERROR_OK, nil
}

func (f *fakeDevice) Uninitialize() (TPCANStatus, error) { f.closings++; return PCAN_ERROR_OK, nil }

func busWith(results ...readResult) *pcanBus {
	return &pcanBus{device: &fakeDevice{results: results}}
}

var (
	errRead   = errors.New("read failed")
	frame     = readResult{msg: &TPCANMsg{ID: 0x123, DLC: 1}}
	withState = readResult{status: PCAN_ERROR_BUSHEAVY, msg: &TPCANMsg{ID: 1, MsgType: PCAN_MESSAGE_STATUS, DLC: 4}}
	warning   = readResult{status: PCAN_ERROR_BUSLIGHT}
	illData   = readResult{status: PCAN_ERROR_ILLDATA}
	busOff    = readResult{status: PCAN_ERROR_BUSOFF}
	notOpen   = readResult{status: PCAN_ERROR_INITIALIZE}
	failed    = readResult{status: PCAN_ERROR_NODRIVER, err: errRead}
)

func TestRecv(t *testing.T) {
	for name, tc := range map[string]struct {
		results []readResult
		wantID  gocan.MessageID // zero if no message is expected
		wantErr bool
	}{
		"message":                 {[]readResult{frame}, 0x123, false},
		"timeout":                 {nil, 0, false},
		"message with bus state":  {[]readResult{withState}, 1, false},
		"recoverable is skipped":  {[]readResult{warning, illData, frame}, 0x123, false},
		"recoverable and timeout": {[]readResult{warning}, 0, false},
		"bus-off":                 {[]readResult{busOff}, 0, true},
		"closed channel":          {[]readResult{notOpen}, 0, true},
		"failed call":             {[]readResult{failed}, 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			msg, err := busWith(tc.results...).Recv(50)
			if (err != nil) != tc.wantErr || (msg != nil) != (tc.wantID != 0) || (msg != nil && msg.ID != tc.wantID) {
				t.Errorf("got %v, %v", msg, err)
			}
		})
	}
}

func TestRecvKeepsDeadlineOnDisturbedBus(t *testing.T) {
	bus := &pcanBus{device: &fakeDevice{results: []readResult{warning}, repeat: true}}
	start := time.Now()
	if msg, err := bus.Recv(50); msg != nil || err != nil {
		t.Errorf("got %v, %v", msg, err)
	}
	if d := time.Since(start); d < 45*time.Millisecond || d > 2*time.Second {
		t.Errorf("returned after %v", d)
	}
}

func TestReadBuffer(t *testing.T) {
	for name, tc := range map[string]struct {
		results []readResult
		repeat  bool
		limit   uint16
		want    int
		wantErr bool
	}{
		"empty":                 {nil, false, 0, 0, false},
		"all":                   {[]readResult{frame, warning, frame, withState}, false, 0, 3, false},
		"limit":                 {[]readResult{frame, frame, frame}, false, 2, 2, false},
		"closed channel":        {[]readResult{notOpen}, true, 0, 0, true},
		"error keeps messages":  {[]readResult{frame, failed}, false, 0, 1, true},
		"permanently disturbed": {[]readResult{warning}, true, 0, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			bus := &pcanBus{device: &fakeDevice{results: tc.results, repeat: tc.repeat}}
			msgs, err := bus.ReadBuffer(tc.limit)
			if len(msgs) != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("got %v, %v", msgs, err)
			}
		})
	}
}

func TestConvertMessageType(t *testing.T) {
	for _, tc := range []struct {
		raw              TPCANMessageType
		want             gocan.MessageType
		isExtended, echo bool
	}{
		{PCAN_MESSAGE_STANDARD, gocan.DataFrame, false, false},
		{PCAN_MESSAGE_EXTENDED, gocan.DataFrame, true, false},
		{PCAN_MESSAGE_RTR, gocan.RemoteFrame, false, false},
		{PCAN_MESSAGE_RTR | PCAN_MESSAGE_EXTENDED, gocan.RemoteFrame, true, false},
		{PCAN_MESSAGE_ECHO, gocan.DataFrame, false, true},
		{PCAN_MESSAGE_ECHO | PCAN_MESSAGE_EXTENDED, gocan.DataFrame, true, true},
		{PCAN_MESSAGE_ECHO | PCAN_MESSAGE_RTR | PCAN_MESSAGE_EXTENDED, gocan.RemoteFrame, true, true},
		{PCAN_MESSAGE_ERRFRAME, gocan.ErrorFrame, false, false},
		{PCAN_MESSAGE_STATUS, gocan.ErrorFrame, false, false},
	} {
		msg := (&pcanBus{}).convertMessage(&TPCANMsg{MsgType: tc.raw}, &TPCANTimestamp{})
		if msg.Type != tc.want || msg.IsExtended != tc.isExtended || msg.IsEcho != tc.echo || msg.IsFD {
			t.Errorf("type 0x%X: got %+v", tc.raw, msg)
		}
	}
}

func TestConvertMessageContent(t *testing.T) {
	bus := &pcanBus{Config: gocan.Config{Channel: "PCAN_USBBUS1"}}

	msg := bus.convertMessage(&TPCANMsg{ID: 0x123, DLC: 2, Data: [8]byte{1, 2, 3}}, &TPCANTimestamp{Millis: 1500, Micros: 7})
	if msg.ID != 0x123 || msg.DLC != 2 || string(msg.Data) != "\x01\x02" || msg.Channel != "PCAN_USBBUS1" {
		t.Errorf("got %+v", msg)
	}
	if msg.TimeStamp != 1 || msg.TimeStampMicros != 1500007 {
		t.Errorf("got timestamps %v s, %v µs", msg.TimeStamp, msg.TimeStampMicros)
	}

	// 2^32 ms and 1 ms
	msg = bus.convertMessage(&TPCANMsg{DLC: 15}, &TPCANTimestamp{Millis: 1, MillisOverflow: 1})
	if msg.TimeStampMicros != 4294967297000 {
		t.Errorf("got timestamp %v µs", msg.TimeStampMicros)
	}
	if len(msg.Data) != 8 || msg.DLC != 15 {
		t.Errorf("got %d bytes, DLC %d", len(msg.Data), msg.DLC)
	}
}

// useDevice makes NewPCANBus open the fake. The returned list contains the order of driver calls
func useDevice(t *testing.T, f *fakeDevice, listenOnlyStatus TPCANStatus) *[]string {
	t.Helper()
	calls := &[]string{}
	oldLoad, oldListen, oldOpen := loadAPI, setListenOnly, openDevice
	t.Cleanup(func() { loadAPI, setListenOnly, openDevice = oldLoad, oldListen, oldOpen })
	loadAPI = func() error { return nil }
	setListenOnly = func(_ TPCANHandle, on bool) (TPCANStatus, error) {
		*calls = append(*calls, fmt.Sprintf("listen-only %v", on))
		return listenOnlyStatus, nil
	}
	openDevice = func(*pcanBus) (TPCANStatus, device, error) {
		*calls = append(*calls, "open")
		return PCAN_ERROR_OK, f, nil
	}
	return calls
}

func testConfig() *gocan.Config {
	return &gocan.Config{Channel: "PCAN_USBBUS1", BaudRate: 500000}
}

func TestNewPCANBusConfig(t *testing.T) {
	f := &fakeDevice{}
	calls := useDevice(t, f, PCAN_ERROR_OK)
	cfg := testConfig()
	cfg.RecvRTRFrames = true
	if _, err := NewPCANBus(cfg); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*calls, []string{"listen-only false", "open"}) {
		t.Errorf("got calls %v", *calls)
	}
	want := map[TPCANParameter]TPCANParameterValue{PCAN_ALLOW_STATUS_FRAMES: 0, PCAN_ALLOW_RTR_FRAMES: 1,
		PCAN_ALLOW_ERROR_FRAMES: 0, PCAN_ALLOW_ECHO_FRAMES: 0}
	if !maps.Equal(f.params, want) || f.resets != 1 {
		t.Errorf("got parameters %v, %d resets", f.params, f.resets)
	}
}

func TestNewPCANBusInvalidConfig(t *testing.T) {
	useDevice(t, &fakeDevice{}, PCAN_ERROR_OK)
	for want, change := range map[error]func(c *gocan.Config){
		ErrInvalidChannel:  func(c *gocan.Config) { c.Channel = "" },
		ErrInvalidBaudRate: func(c *gocan.Config) { c.BaudRate = 1 },
		ErrInvalidBusState: func(c *gocan.Config) { c.BusState = 2 },
	} {
		cfg := testConfig()
		change(cfg)
		if bus, err := NewPCANBus(cfg); bus != nil || !errors.Is(err, want) {
			t.Errorf("got %v, want %v", err, want)
		}
	}
}

func TestNewPCANBusParameterErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status  TPCANStatus
		enable  bool
		wantErr bool
	}{
		"unsupported and not needed": {PCAN_ERROR_ILLPARAMTYPE, false, false},
		"unsupported but needed":     {PCAN_ERROR_ILLPARAMTYPE, true, true},
		"failed":                     {PCAN_ERROR_ILLHW, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeDevice{onSet: func(param TPCANParameter) TPCANStatus {
				if param == PCAN_ALLOW_ECHO_FRAMES {
					return tc.status
				}
				return PCAN_ERROR_OK
			}}
			useDevice(t, f, PCAN_ERROR_OK)
			cfg := testConfig()
			cfg.RecvEchoFrames = tc.enable
			bus, err := NewPCANBus(cfg)
			if (err != nil) != tc.wantErr || (bus == nil) != tc.wantErr {
				t.Errorf("got %v, %v", bus, err)
			}
			if closed := f.closings == 1; closed != tc.wantErr {
				t.Errorf("channel closed %d times", f.closings)
			}
		})
	}
}

func TestPassiveBus(t *testing.T) {
	f := &fakeDevice{}
	calls := useDevice(t, f, PCAN_ERROR_OK)
	cfg := testConfig()
	cfg.BusState = gocan.PASSIVE
	bus, err := NewPCANBus(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*calls, []string{"listen-only true", "open"}) {
		t.Errorf("got calls %v", *calls)
	}
	if err := bus.Send(&gocan.Message{ID: 1}); !errors.Is(err, ErrListenOnly) || len(f.written) != 0 {
		t.Errorf("got %v, written %v", err, f.written)
	}
}

func TestListenOnlyNotSupported(t *testing.T) {
	calls := useDevice(t, &fakeDevice{}, PCAN_ERROR_ILLPARAMTYPE)
	cfg := testConfig()
	if _, err := NewPCANBus(cfg); err != nil {
		t.Errorf("active bus: %v", err)
	}
	*calls = nil
	cfg.BusState = gocan.PASSIVE
	if _, err := NewPCANBus(cfg); err == nil || slices.Contains(*calls, "open") {
		t.Errorf("passive bus was opened: %v, %v", err, *calls)
	}
}

func TestSend(t *testing.T) {
	for name, tc := range map[string]struct {
		msg  *gocan.Message
		want *TPCANMsg // nil if an error is expected
	}{
		"standard":            {&gocan.Message{ID: 0x7FF, Data: []byte{1, 2}, DLC: 8}, &TPCANMsg{ID: 0x7FF, DLC: 2, Data: [8]byte{1, 2}}},
		"extended":            {&gocan.Message{ID: 0x1FFFFFFF, IsExtended: true}, &TPCANMsg{ID: 0x1FFFFFFF, MsgType: PCAN_MESSAGE_EXTENDED}},
		"remote":              {&gocan.Message{ID: 1, Type: gocan.RemoteFrame, DLC: 4}, &TPCANMsg{ID: 1, MsgType: PCAN_MESSAGE_RTR, DLC: 4}},
		"extended remote":     {&gocan.Message{ID: 1, Type: gocan.RemoteFrame, IsExtended: true}, &TPCANMsg{ID: 1, MsgType: PCAN_MESSAGE_RTR | PCAN_MESSAGE_EXTENDED}},
		"nil":                 {nil, nil},
		"too long":            {&gocan.Message{Data: make([]byte, 9)}, nil},
		"remote DLC":          {&gocan.Message{Type: gocan.RemoteFrame, DLC: 9}, nil},
		"standard ID too big": {&gocan.Message{ID: 0x800}, nil},
		"extended ID too big": {&gocan.Message{ID: 0x20000000, IsExtended: true}, nil},
		"error frame":         {&gocan.Message{Type: gocan.ErrorFrame}, nil},
		"FD":                  {&gocan.Message{IsFD: true}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeDevice{}
			err := (&pcanBus{device: f}).Send(tc.msg)
			if tc.want == nil {
				if err == nil || len(f.written) != 0 {
					t.Errorf("got %v, written %v", err, f.written)
				}
			} else if err != nil || len(f.written) != 1 || f.written[0] != *tc.want {
				t.Errorf("got %v, written %+v", err, f.written)
			}
		})
	}
}

func TestShutdownTwice(t *testing.T) {
	f := &fakeDevice{}
	bus := &pcanBus{device: f}
	for i := 0; i < 2; i++ {
		if err := bus.Shutdown(); err != nil {
			t.Errorf("call %d: %v", i+1, err)
		}
	}
	if f.closings != 1 {
		t.Errorf("closed %d times", f.closings)
	}
}

func TestToChannelCondition(t *testing.T) {
	for raw, want := range map[TPCANCHannelCondition]gocan.ChannelCondition{
		PCAN_CHANNEL_UNAVAILABLE: gocan.Unavailable,
		PCAN_CHANNEL_AVAILABLE:   gocan.Available,
		PCAN_CHANNEL_OCCUPIED:    gocan.Occupied,
		PCAN_CHANNEL_PCANVIEW:    gocan.Occupied,
		0xFF:                     gocan.Invalid,
	} {
		if got := toChannelCondition(raw); got != want {
			t.Errorf("condition %d: got %d, want %d", raw, got, want)
		}
	}
}
