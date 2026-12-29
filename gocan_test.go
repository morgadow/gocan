package gocan

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestConfigJSON(t *testing.T) {
	want := Config{
		BusType: "pcan", Channel: "PCAN_USBBUS1", ListenOnly: true, RecvRTRFrames: true,
		FD: &FDTiming{80_000_000, BitTiming{2, 63, 16, 16}, BitTiming{2, 15, 4, 4}},
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Config
	if err := json.Unmarshal(data, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v from %s", got, err, data)
	}

	// file of v1 without removed fields, not given fields keep their value
	got = Config{RecvEchoFrames: true}
	v1 := `{"busType": "pcan", "channel": "PCAN_USBBUS1", "baudRate": 500000, "RecvStatusFrames": true}`
	want = Config{BusType: "pcan", Channel: "PCAN_USBBUS1", BaudRate: 500000, RecvStatusFrames: true, RecvEchoFrames: true}
	if err := json.Unmarshal([]byte(v1), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestConfigJSONErrors(t *testing.T) {
	for data, want := range map[string]string{
		`{"BusState": 1}`:               "listenOnly",
		`{"busstate": 0}`:               "listenOnly",
		`{"isFD": true}`:                `"fd"`,
		`{"Parameter": "f_clock=1"}`:    `"fd"`,
		`{"baudRate": "500000"}`:        "baudRate",
		`[{"channel": "PCAN_USBBUS1"}]`: "array",
		`{"channel": "PCAN_USBBUS1"`:    "unexpected end",
	} {
		if err := json.Unmarshal([]byte(data), new(Config)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", data, err)
		}
	}
}

func TestNames(t *testing.T) {
	for got, want := range map[string]string{
		StatusFrame.String(): "StatusFrame", BusOff.String(): "BusOff", Invalid.String(): "Invalid", BusState(9).String(): "BusState(9)",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
