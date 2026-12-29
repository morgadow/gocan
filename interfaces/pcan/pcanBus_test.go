package pcan

import (
	"errors"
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
}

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

func (f *fakeDevice) Write(msg *TPCANMsg) (TPCANStatus, error) { return PCAN_ERROR_OK, nil }
func (f *fakeDevice) Uninitialize() (TPCANStatus, error)       { return PCAN_ERROR_OK, nil }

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
