//go:build hardware

package test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/morgadow/gocan/interfaces/pcan"
)

func TestBasicCalls(t *testing.T) {
	openChannel(t)
	status, err := pcan.GetStatus(testHandle)
	requireOK(t, "GetStatus", status, err)
	status, err = pcan.Reset(testHandle)
	requireOK(t, "Reset", status, err)
	status, err = pcan.Write(testHandle, pcan.TPCANMsg{ID: 0x123, DLC: 8, Data: [8]byte{0, 1, 2, 3, 4, 5, 6, 7}})
	requireOK(t, "Write", status, err)
	status, err = pcan.Uninitialize(testHandle)
	requireOK(t, "Uninitialize", status, err)

	status, err = pcan.Initialize(testHandle, pcan.PCAN_BAUD_500K, pcan.PCAN_DEFAULT_HW_TYPE, pcan.PCAN_DEFAULT_IO_PORT, pcan.PCAN_DEFAULT_INTERRUPT)
	requireOK(t, "Initialize", status, err)
}

func TestFilterState(t *testing.T) {
	openChannel(t)
	expect := func(want pcan.TPCANFilterValue) {
		t.Helper()
		status, val, err := pcan.GetParameter(testHandle, pcan.PCAN_MESSAGE_FILTER)
		requireOK(t, "GetParameter", status, err)
		if pcan.TPCANFilterValue(val) != want {
			t.Errorf("filter is %d, want %d", val, want)
		}
	}
	expect(pcan.PCAN_FILTER_OPEN)
	for _, mode := range []pcan.TPCANMode{pcan.PCAN_MODE_STANDARD, pcan.PCAN_MODE_EXTENDED} {
		status, err := pcan.SetFilter(testHandle, 0x100, 0x200, mode)
		requireOK(t, "SetFilter", status, err)
		expect(pcan.PCAN_FILTER_CUSTOM)
		status, err = pcan.ResetFilter(testHandle)
		requireOK(t, "ResetFilter", status, err)
		expect(pcan.PCAN_FILTER_OPEN)
	}
}

func TestSwitchParameters(t *testing.T) {
	openChannel(t)
	for name, param := range map[string]pcan.TPCANParameter{
		"status frames": pcan.PCAN_ALLOW_STATUS_FRAMES,
		"error frames":  pcan.PCAN_ALLOW_ERROR_FRAMES,
		"RTR frames":    pcan.PCAN_ALLOW_RTR_FRAMES,
		"echo frames":   pcan.PCAN_ALLOW_ECHO_FRAMES,
		"identifying":   pcan.PCAN_CHANNEL_IDENTIFYING,
		"listen-only":   pcan.PCAN_LISTEN_ONLY,
	} {
		for _, want := range []pcan.TPCANParameterValue{pcan.PCAN_PARAMETER_ON, pcan.PCAN_PARAMETER_OFF} {
			status, err := pcan.SetParameter(testHandle, param, want)
			requireOK(t, name, status, err)
			status, got, err := pcan.GetParameter(testHandle, param)
			requireOK(t, name, status, err)
			if got != want {
				t.Errorf("%s: got %d, want %d", name, got, want)
			}
		}
	}
}

func TestErrorText(t *testing.T) {
	if err := pcan.LoadAPI(); err != nil {
		t.Fatal(err)
	}
	for language, want := range map[pcan.TPCANLanguage]string{pcan.LanguageGerman: "Kein Fehler", pcan.LanguageEnglish: "No Error"} {
		status, buffer, err := pcan.GetErrorText(pcan.PCAN_ERROR_OK, language)
		requireOK(t, "GetErrorText", status, err)
		if text, _, _ := bytes.Cut(buffer[:], []byte{0}); string(text) != want {
			t.Errorf("got %q, want %q", text, want)
		}
	}
}

func TestFindChannel(t *testing.T) {
	status, handle, err := pcan.LookUpChannel("PCAN_USB", "", "0", "")
	requireOK(t, "LookUpChannel", status, err)
	if handle == pcan.PCAN_NONEBUS {
		t.Error("LookUpChannel: no channel found")
	}

	count, err := pcan.AttachedChannelsCount()
	if err != nil || count < 1 {
		t.Errorf("AttachedChannelsCount: got %d, %v", count, err)
	}
	names, err := pcan.AttachedChannelsNames()
	if err != nil || !slices.Contains(names, testChannel) {
		t.Errorf("AttachedChannelsNames: got %v, %v", names, err)
	}
	infos, err := pcan.AttachedChannels_Extended()
	if err != nil || !slices.ContainsFunc(infos, func(i pcan.TPCANChannelInformation) bool {
		return i.Channel == testHandle && i.DeviceType == pcan.PCAN_USB
	}) {
		t.Errorf("AttachedChannels_Extended: got %v, %v", infos, err)
	}
}
