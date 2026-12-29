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
