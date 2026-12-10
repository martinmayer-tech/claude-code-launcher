package cli

import "testing"

func TestReq002TUISessionsReportTheRestartFlag(t *testing.T) {
	e := newReopenEnv(t)
	e.flag(t, "api", e.repo, "id-api")
	got, err := (tuiBackend{}).Sessions()
	if err != nil || len(got) != 1 || !got[0].EndedAtRestart {
		t.Fatalf("sessions %+v, err %v", got, err)
	}
}
