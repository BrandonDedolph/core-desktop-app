package library

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCapsMatchTheFirmware: the three caps are C #defines duplicated into Go
// constants. Past a cap the device drops records silently — no error, no log,
// the songs simply are not in the library — so the host has to know the real
// numbers. This is the test that keeps the copy honest.
//
// It searches the firmware's whole core/ tree for each #define rather than
// one file, so moving a define between files (they went from
// core/kernel/main.c to core/app/library.h) does not blind it. Tests are
// skipped: a test may define its own smaller cap. A define found with two
// different values is a failure, not a pick.
func TestCapsMatchTheFirmware(t *testing.T) {
	core := filepath.Join(repoRoot(t), "core")
	wants := []struct {
		define string
		go_    int
	}{
		{"LIB_MAX_SONGS", MaxSongs},
		{"LIB_MAX_ALBUMS", MaxAlbums},
		{"LIB_MAX_GENRES", MaxGenres},
	}
	res := make([]*regexp.Regexp, len(wants))
	for i, w := range wants {
		res[i] = regexp.MustCompile(`(?m)^\s*#\s*define\s+` + w.define + `\s+(\d+)`)
	}
	found := make([]map[int][]string, len(wants)) // value -> files
	for i := range found {
		found[i] = map[int][]string{}
	}
	err := filepath.WalkDir(core, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "tests", ".git":
				return filepath.SkipDir
			}
			if strings.HasPrefix(d.Name(), "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(p); ext != ".h" && ext != ".c" {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(core, p)
		for i, re := range res {
			for _, m := range re.FindAllSubmatch(src, -1) {
				v := atoi(string(m[1]))
				found[i][v] = append(found[i][v], rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("search %s: %v", core, err)
	}
	for i, w := range wants {
		switch len(found[i]) {
		case 0:
			t.Errorf("%s is not #defined anywhere under %s — the cap check is blind", w.define, core)
		case 1:
			for v, files := range found[i] {
				if v != w.go_ {
					t.Errorf("%s is %d in the firmware (%s), %d here", w.define, v, strings.Join(files, ", "), w.go_)
				}
			}
		default:
			t.Errorf("%s has more than one value in the firmware: %v", w.define, found[i])
		}
	}
}
