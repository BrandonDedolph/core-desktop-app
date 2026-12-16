package app

import (
	"context"
	"fmt"
)

// The app updates itself (library plan L6): ··· → Update the app to vX.Y.Z
// asks once, then downloads this computer's core-app and core from the
// release, checks each against the .sha256 beside it, swaps them in
// (internal/selfupdate: on Windows the running files become *.old.exe,
// which the next start deletes) and starts the new app. A failure leaves
// both programs as they were and the log says why.

// appUpdateLabel is the menu item: the action and the release it installs.
func appUpdateLabel(tag string) string { return "Update the app to " + tag }

// appUpdateQuestion is the one Yes/Cancel dialog's body.
func appUpdateQuestion(tag string) string {
	return "It downloads " + tag + ", replaces this program and core.exe beside it, and restarts."
}

// startAppUpdate is the menu item's job.
func (u *UI) startAppUpdate() {
	tag := u.st.NewerApp
	if tag == "" {
		return
	}
	u.start(JobAppUpdate, func(ctx context.Context, emit func(Event)) error {
		answer, err := u.ask(ctx, &dialogRequest{
			title:   "Update the app?",
			body:    appUpdateQuestion(tag),
			prose:   true,
			okLabel: "Yes",
		})
		if err != nil {
			return err
		}
		if answer == CancelAnswer {
			emit(Event{Kind: EventLog, Text: "app update: cancelled; nothing was downloaded"})
			return nil
		}
		exe, err := u.be.UpdateApp(ctx, tag, emit)
		if err != nil {
			return fmt.Errorf("%w — the app was left as it was", err)
		}
		emit(Event{Kind: EventLog, Text: "updated to " + tag + "; starting it"})
		return u.be.RelaunchApp(exe)
	})
}
