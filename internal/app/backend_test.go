package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BrandonDedolph/core-lib/flasher"

	"github.com/BrandonDedolph/core-lib/syncer"
)

func TestRefreshJobFillsTheDeviceCard(t *testing.T) {
	f := &fakeBackend{
		dev: Device{Found: true, Path: "/dev/sdb", Model: "iPod Video 5.5G 80 GB", Volume: "/media/IPOD"},
		lib: Library{Present: true, Songs: 928, Albums: 101, IndexBytes: 237584, ConfigValid: true, LogValid: true},
	}
	u := NewUI(Options{Backend: f})
	u.startRefresh()
	settle(u)

	if !u.st.Device.Found || u.st.Device.Path != "/dev/sdb" {
		t.Fatalf("the device card was not filled in: %+v", u.st.Device)
	}
	if u.st.Library.Songs != 928 {
		t.Errorf("the library half was not filled in: %+v", u.st.Library)
	}
	if u.st.Job == nil || !u.st.Job.Done {
		t.Errorf("the job did not finish: %+v", u.st.Job)
	}
}

func TestDryRunAndSyncPassTheRightOptions(t *testing.T) {
	f := &fakeBackend{}
	u := newTestUI(f)

	u.startSync(JobDryRun)
	settle(u)
	u.startSync(JobSync)
	settle(u)

	if len(f.syncCalls) != 2 {
		t.Fatalf("got %d Sync calls, want 2", len(f.syncCalls))
	}
	if !f.syncCalls[0].DryRun {
		t.Error("the Dry run button did not set DryRun")
	}
	if f.syncCalls[1].DryRun || f.syncCalls[1].Prune {
		t.Errorf("the Sync button set DryRun=%v Prune=%v", f.syncCalls[1].DryRun, f.syncCalls[1].Prune)
	}
	for i, o := range f.syncCalls {
		if o.Src != "/src" || o.Dst != `D:\` {
			t.Errorf("call %d: Src=%q Dst=%q", i, o.Src, o.Dst)
		}
	}
}

func TestSyncWithoutASourceOrVolumeRefuses(t *testing.T) {
	f := &fakeBackend{}
	u := NewUI(Options{Backend: f})
	u.startSync(JobSync)
	settle(u)
	if len(f.syncCalls) != 0 {
		t.Fatal("a sync ran with no source configured")
	}
	if u.st.Job == nil || !u.st.Job.Failed || !strings.Contains(u.st.Job.Text, "no music folder") {
		t.Errorf("the refusal is not actionable: %+v", u.st.Job)
	}
}

func TestSyncPruneIsTwoDialogsAndADryRunFirst(t *testing.T) {
	f := &fakeBackend{plans: []*syncer.Plan{
		{Albums: 3, Prune: []string{"Music/Old - Band/01. a.flac", "Music/Old - Band/folder.art"}, PruneBytes: 1234},
	}}
	u := newTestUI(f)
	answered := answerDialogs(u, "yes", "remove")
	u.startSync(JobSyncPrune)
	settle(u)

	if n := <-answered; n != 2 {
		t.Fatalf("%d dialogs were raised, want 2", n)
	}
	if len(f.syncCalls) != 2 {
		t.Fatalf("got %d Sync calls, want 2 (a dry run and the real one)", len(f.syncCalls))
	}
	if !f.syncCalls[0].DryRun || !f.syncCalls[0].Prune {
		t.Errorf("the first call is not a pruning dry run: %+v", f.syncCalls[0])
	}
	if f.syncCalls[1].DryRun || !f.syncCalls[1].Prune || !f.syncCalls[1].Yes {
		t.Errorf("the second call is not a confirmed prune: %+v", f.syncCalls[1])
	}
}

func TestSyncPruneCancelledAtTheList(t *testing.T) {
	f := &fakeBackend{plans: []*syncer.Plan{
		{Albums: 3, Prune: []string{"Music/Old - Band/01. a.flac"}},
	}}
	u := newTestUI(f)
	answerDialogs(u, "yes", "")
	u.startSync(JobSyncPrune)
	settle(u)

	if len(f.syncCalls) != 1 {
		t.Fatalf("got %d Sync calls, want 1 — nothing may be deleted after a Cancel", len(f.syncCalls))
	}
	if u.st.Job == nil || !u.st.Job.Failed {
		t.Fatalf("the job did not fail: %+v", u.st.Job)
	}
}

func TestSyncPruneCancelledAtTheFirstDialog(t *testing.T) {
	f := &fakeBackend{}
	u := newTestUI(f)
	answerDialogs(u, "")
	u.startSync(JobSyncPrune)
	settle(u)
	if len(f.syncCalls) != 0 {
		t.Fatalf("a cancelled prune still ran %d Sync calls", len(f.syncCalls))
	}
}

func TestSyncPruneWithNoOrphansFallsBackToASync(t *testing.T) {
	f := &fakeBackend{plans: []*syncer.Plan{{Albums: 3}}}
	u := newTestUI(f)
	answerDialogs(u, "yes")
	u.startSync(JobSyncPrune)
	settle(u)
	if len(f.syncCalls) != 2 {
		t.Fatalf("got %d Sync calls, want 2", len(f.syncCalls))
	}
	if f.syncCalls[1].Prune {
		t.Error("the fallback sync still had Prune set")
	}
}

func TestCheckFillsTheRelease(t *testing.T) {
	f := &fakeBackend{rel: Release{Checked: true, Tag: "v0.1.3", Asset: "core.ipod", Notes: "notes"}}
	u := newTestUI(f)
	u.startCheck()
	settle(u)
	if u.st.Release.Tag != "v0.1.3" {
		t.Fatalf("the release was not recorded: %+v", u.st.Release)
	}
	if !strings.Contains(strings.Join(u.st.Log, "\n"), "latest release: v0.1.3") {
		t.Errorf("the log does not name the release: %q", u.st.Log)
	}
}

func TestUpdateWithoutACheckRefuses(t *testing.T) {
	f := &fakeBackend{}
	u := newTestUI(f)
	u.startUpdate()
	settle(u)
	if u.st.Job == nil || !u.st.Job.Failed || !strings.Contains(u.st.Job.Text, "Check for updates first") {
		t.Errorf("update with no release ran anyway: %+v", u.st.Job)
	}
}

func TestUpdateDownloadsThenFlashes(t *testing.T) {
	f := &fakeBackend{
		dev:         Device{Found: true, Path: `\\.\PhysicalDrive2`, Tested: true},
		rel:         Release{Checked: true, Tag: "v0.1.3"},
		downloaded:  "/cache/core.ipod",
		flashPrompt: flasher.ConfirmPrompt(`\\.\PhysicalDrive2`),
	}
	u := newTestUI(f)
	u.st.Release = f.rel
	u.st.Device = f.dev
	answerDialogs(u, `\\.\PhysicalDrive2`)
	u.startUpdate()
	settle(u)

	if len(f.flashCalls) != 1 || f.flashCalls[0] != "/cache/core.ipod" {
		t.Fatalf("Flash was called with %q", f.flashCalls)
	}
	if u.st.Job == nil || u.st.Job.Failed {
		t.Errorf("the update failed: %+v", u.st.Job)
	}
}

func TestFlashDialogCarriesThePlanAndHoldsOnTestedHardware(t *testing.T) {
	f := &fakeBackend{
		dev:         Device{Found: true, Path: `\\.\PhysicalDrive2`, Volume: `D:\`, Tested: true},
		flashPrompt: flasher.ConfirmPrompt(`\\.\PhysicalDrive2`),
	}
	u := newTestUI(f)
	u.st.Device = f.dev

	// Wait for the dialog the way a person would: until it appears or a
	// deadline passes. A bounded busy loop here once missed the request
	// when the job did a little more work before asking, and the job then
	// waited on its reply forever (the whole package hung for ten minutes).
	seenCh := make(chan *dialogRequest, 1)
	go func() {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			u.mu.Lock()
			req := u.askQueue
			if req != nil {
				u.askQueue = nil
			}
			u.mu.Unlock()
			if req != nil {
				req.reply <- `\\.\PhysicalDrive2`
				seenCh <- req
				return
			}
			time.Sleep(time.Millisecond)
		}
		seenCh <- nil
	}()
	u.startFlash("/img/core.ipod")
	settle(u)

	seen := <-seenCh
	if seen == nil {
		t.Fatal("no confirmation dialog was raised")
	}
	if !strings.Contains(seen.plan, "image   /img/core.ipod") {
		t.Errorf("the dialog does not carry the flasher's plan:\n%s", seen.plan)
	}
	// Tested hardware: the gate is the hold, which answers with the path
	// the window identified; nothing is typed.
	if !seen.hold || seen.holdAnswer != `\\.\PhysicalDrive2` || seen.want != "" {
		t.Errorf("tested hardware: hold=%v answer=%q want=%q", seen.hold, seen.holdAnswer, seen.want)
	}
	if f.flashAnswer != `\\.\PhysicalDrive2` {
		t.Errorf("the flasher got %q as the confirmation", f.flashAnswer)
	}
}

func TestFlashWithNoFileRefuses(t *testing.T) {
	u := newTestUI(&fakeBackend{})
	u.startFlash("")
	settle(u)
	if u.st.Job == nil || !u.st.Job.Failed || !strings.Contains(u.st.Job.Text, "no image") {
		t.Errorf("flash with no file: %+v", u.st.Job)
	}
}

func TestDevicePathFromPrompt(t *testing.T) {
	for _, c := range []struct {
		in, want string
		ok       bool
	}{
		{flasher.ConfirmPrompt(`\\.\PhysicalDrive2`), `\\.\PhysicalDrive2`, true},
		{flasher.ConfirmPrompt("/dev/sdb"), "/dev/sdb", true},
		{`type the device path (\\.\PhysicalDrive2) to confirm: `, "", false},
		{"are you sure? ", "", false},
	} {
		got, ok := devicePathFromPrompt(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("devicePathFromPrompt(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestFlashRefusesAnUnknownPromptShape(t *testing.T) {
	f := &fakeBackend{dev: Device{Found: true, Path: `\\.\PhysicalDrive2`},
		flashPrompt: "are you sure? "}
	u := newTestUI(f)
	u.startFlash("core.ipod")
	settle(u)
	if u.st.Job == nil || !u.st.Job.Failed || !strings.Contains(u.st.Job.Text, "not in the form") {
		t.Errorf("unknown prompt: %+v", u.st.Job)
	}
	if f.flashAnswer != "" {
		t.Errorf("an answer %q reached the flasher", f.flashAnswer)
	}
}

func TestBackupAndEjectJobs(t *testing.T) {
	f := &fakeBackend{}
	u := newTestUI(f)

	u.startBackup()
	settle(u)
	if f.backupCalls != 1 {
		t.Errorf("Backup was called %d times", f.backupCalls)
	}
	if !strings.Contains(strings.Join(u.st.Log, "\n"), "backup written: /tmp/fwpart-1-x.bin") {
		t.Errorf("the backup path was not logged: %q", u.st.Log)
	}

	u.startEject()
	settle(u)
	if len(f.ejectCalls) != 1 || f.ejectCalls[0] != `D:\` {
		t.Errorf("Eject was called with %q", f.ejectCalls)
	}
}

func TestEjectWithoutAVolumeRefuses(t *testing.T) {
	f := &fakeBackend{}
	u := NewUI(Options{Backend: f})
	u.startEject()
	settle(u)
	if len(f.ejectCalls) != 0 {
		t.Fatal("eject ran with no volume")
	}
	if u.st.Job == nil || !u.st.Job.Failed {
		t.Errorf("eject with no volume did not fail: %+v", u.st.Job)
	}
}

func TestASecondJobWhileBusyIsRefused(t *testing.T) {
	f := &fakeBackend{block: make(chan struct{})}
	u := newTestUI(f)
	u.startSync(JobSync)
	for i := 0; i < 1000 && !u.run.Busy(); i++ {
	}
	u.startBackup()
	if f.backupCalls != 0 {
		t.Error("a backup started while a sync was running")
	}
	if !strings.Contains(strings.Join(u.st.Log, "\n"), ErrBusy.Error()) {
		t.Errorf("the refusal was not logged: %q", u.st.Log)
	}
	close(f.block)
	settle(u)
}

func TestErrorsFromTheBackendReachTheState(t *testing.T) {
	f := &fakeBackend{refreshErr: errors.New("disk: no iPod found")}
	u := NewUI(Options{Backend: f})
	u.startRefresh()
	settle(u)
	if u.st.Job == nil || !u.st.Job.Failed || u.st.Job.Text != "disk: no iPod found" {
		t.Fatalf("job status = %+v", u.st.Job)
	}
	if !strings.Contains(strings.Join(u.st.Log, "\n"), "error: disk: no iPod found") {
		t.Errorf("the error is not in the log: %q", u.st.Log)
	}
}
