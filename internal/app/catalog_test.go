package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/BrandonDedolph/core-lib/library"
	"github.com/BrandonDedolph/core-lib/syncer"
)

func TestTheGenresAreThePlansThroughTheGenreMap(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFLACAlbum(t, src, "Untrue", "Burial", "Electronic", 2)
	writeFLACAlbum(t, src, "24", "Arizona Zervas", "Rap, Trap", 3)           // mapped below
	writeFLACAlbum(t, src, "Sometimes", "Little Simz", "UK Hip Hop, Rap", 2) // unmapped: first of the list
	mapFile := filepath.Join(t.TempDir(), "genres.json")
	if err := os.WriteFile(mapFile, []byte(`{"genres": {"Arizona Zervas": "Hip-Hop"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	o := syncer.Options{Src: src, Dst: dst, DryRun: true, NoArt: true, GenreMap: mapFile}
	scan, err := syncer.ScanSource(o)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := syncer.MakePlan(o, scan)
	if err != nil {
		t.Fatal(err)
	}
	albums := AlbumsFromPlan(plan)
	c := BuildCatalog(albums)
	var got []string
	for _, g := range c.Genres {
		got = append(got, g.Name+": "+g.Facts)
	}
	want := []string{"Electronic: 1 artist · 1 album", "Hip-Hop: 1 artist · 1 album", "UK Hip Hop: 1 artist · 1 album"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("genres = %q\n      want %q", got, want)
	}
	if len(c.Songs) != 7 {
		t.Fatalf("%d songs, want 7", len(c.Songs))
	}
	for _, a := range albums {
		if a.Artist == "" || len(a.Songs) != a.Tracks {
			t.Errorf("%s: artist %q, %d songs of %d", a.Title, a.Artist, len(a.Songs), a.Tracks)
		}
		for _, s := range a.Songs {
			// The iPod has nothing yet: every file is a copy of a new one.
			if s.State != TileNew || s.Size == 0 || s.Length <= time.Minute || s.Path == "" {
				t.Errorf("%s / %s: %+v", a.Title, s.Title, s)
			}
		}
	}
}

func TestASongsStateIsItsFiles(t *testing.T) {
	plan := &syncer.Plan{
		Copy: []syncer.FileOp{
			{Src: "/m/A/01.flac", Album: "X - A", Why: syncer.WhyNew, Size: 10},
			{Src: "/m/A/02.flac", Album: "X - A", Why: syncer.WhyTime, Size: 20},
		},
		Skip: []syncer.FileOp{{Src: "/m/A/03.flac", Album: "X - A", Why: syncer.WhySame, Size: 30}},
		Scan: &library.Scan{Albums: []library.Album{{SrcDir: "/m/A", FolderArtist: "X", DeviceFolder: "X - A",
			Tracks: []library.Track{
				{SrcPath: "/m/A/01.flac", Title: "One", Artist: "X", TagArtist: "X feat. Y", Track: 1, Disc: 1},
				{SrcPath: "/m/A/02.flac", Title: "Two", Artist: "X", Track: 2, Disc: 1},
				{SrcPath: "/m/A/03.flac", Title: "Three", Artist: "X", Track: 3, Disc: 1, Genre: "Rock"},
			}}}},
	}
	albums := AlbumsFromPlan(plan)
	if len(albums) != 1 || len(albums[0].Songs) != 3 {
		t.Fatalf("albums = %+v", albums)
	}
	s := albums[0].Songs
	if s[0].State != TileNew || s[1].State != TileChanged || s[2].State != TileOnDevice {
		t.Errorf("states = %v %v %v, want NEW, CHANGED, on the iPod", s[0].State, s[1].State, s[2].State)
	}
	if s[0].Artist != "X feat. Y" || s[1].Artist != "X" || s[2].Size != 30 {
		t.Errorf("songs = %+v", s)
	}
	// A sync that went through puts every song on the iPod.
	markSynced(albums)
	for _, x := range albums[0].Songs {
		if x.State != TileOnDevice {
			t.Errorf("after the sync %s is %v", x.Title, x.State)
		}
	}
}
