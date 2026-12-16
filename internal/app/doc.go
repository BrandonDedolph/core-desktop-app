// Package app is core-app, the desktop application: a Gio window over
// core-lib/session, the model, jobs and backend core-tui drives too.
// ui.go turns a session.State into widgets and never does I/O, and run.go
// owns the window. session_aliases.go keeps the session names unqualified
// here.
package app
