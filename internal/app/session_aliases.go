package app

import "github.com/BrandonDedolph/core-lib/session"

// The model, the jobs and the backend live in core-lib/session, shared with
// core-tui. These aliases (one per exported name) keep this package reading as
// it did before the split; a name session gains is added here by hand.

type (
	Action      = session.Action
	Album       = session.Album
	Artist      = session.Artist
	Backend     = session.Backend
	Backups     = session.Backups
	Catalog     = session.Catalog
	Category    = session.Category
	Config      = session.Config
	Device      = session.Device
	Event       = session.Event
	EventKind   = session.EventKind
	Genre       = session.Genre
	JobKind     = session.JobKind
	JobStatus   = session.JobStatus
	Library     = session.Library
	LogTab      = session.LogTab
	MusicView   = session.MusicView
	NowPlaying  = session.NowPlaying
	Phase       = session.Phase
	RealBackend = session.RealBackend
	Release     = session.Release
	Runner      = session.Runner
	Song        = session.Song
	SongRow     = session.SongRow
	SongSort    = session.SongSort
	State       = session.State
	Tab         = session.Tab
	Theme       = session.Theme
	TileState   = session.TileState
	Track       = session.Track
	WindowSize  = session.WindowSize
)

const (
	ActionEject       = session.ActionEject
	ActionInstall     = session.ActionInstall
	ActionNone        = session.ActionNone
	ActionSync        = session.ActionSync
	ActionUpdate      = session.ActionUpdate
	CatArt            = session.CatArt
	CatAttention      = session.CatAttention
	CatDiscs          = session.CatDiscs
	CatDuplicates     = session.CatDuplicates
	CatFolders        = session.CatFolders
	CatLowRes         = session.CatLowRes
	CatNames          = session.CatNames
	CoverNoteFor      = session.CoverNoteFor
	DefaultDeviceName = session.DefaultDeviceName
	DefaultWindowH    = session.DefaultWindowH
	DefaultWindowW    = session.DefaultWindowW
	EndedFor          = session.EndedFor
	EventBuffer       = session.EventBuffer
	EventDone         = session.EventDone
	EventError        = session.EventError
	EventLog          = session.EventLog
	EventProgress     = session.EventProgress
	JobAdd            = session.JobAdd
	JobAppUpdate      = session.JobAppUpdate
	JobApplyCover     = session.JobApplyCover
	JobArt            = session.JobArt
	JobBackup         = session.JobBackup
	JobCheck          = session.JobCheck
	JobDryRun         = session.JobDryRun
	JobEditTags       = session.JobEditTags
	JobEject          = session.JobEject
	JobFix            = session.JobFix
	JobFlash          = session.JobFlash
	JobInspect        = session.JobInspect
	JobInstall        = session.JobInstall
	JobKeepAlbum      = session.JobKeepAlbum
	JobNone           = session.JobNone
	JobRefresh        = session.JobRefresh
	JobRename         = session.JobRename
	JobSync           = session.JobSync
	JobSyncPrune      = session.JobSyncPrune
	JobUndoFix        = session.JobUndoFix
	JobUpdate         = session.JobUpdate
	LogLines          = session.LogLines
	LogTabIPod        = session.LogTabIPod
	LogTabWindow      = session.LogTabWindow
	MinFirmware       = session.MinFirmware
	PhaseLooking      = session.PhaseLooking
	PhaseNotInstalled = session.PhaseNotInstalled
	PhaseReady        = session.PhaseReady
	SortAlbum         = session.SortAlbum
	SortArtist        = session.SortArtist
	SortTime          = session.SortTime
	SortTitle         = session.SortTitle
	TabAlbums         = session.TabAlbums
	TabDetails        = session.TabDetails
	TabFix            = session.TabFix
	ThemeLinen        = session.ThemeLinen
	ThemeOnyx         = session.ThemeOnyx
	ThemeSystem       = session.ThemeSystem
	TileChanged       = session.TileChanged
	TileNew           = session.TileNew
	TileOnDevice      = session.TileOnDevice
	TooOldText        = session.TooOldText
	UpdateCheckNever  = session.UpdateCheckNever
	ViewAlbums        = session.ViewAlbums
	ViewArtists       = session.ViewArtists
	ViewGenres        = session.ViewGenres
	ViewSongs         = session.ViewSongs
	WindowMinHeight   = session.WindowMinHeight
	WindowMinWidth    = session.WindowMinWidth
)

var (
	Categories     = session.Categories
	ErrBusy        = session.ErrBusy
	ErrNoThumb     = session.ErrNoThumb
	AlbumPicture   = session.AlbumPicture
	ArtistPicKey   = session.ArtistPicKey
	BuildCatalog   = session.BuildCatalog
	CLIPath        = session.CLIPath
	ConfigPath     = session.ConfigPath
	DiscMoves      = session.DiscMoves
	Downscale      = session.Downscale
	FolderMoves    = session.FolderMoves
	HumanBinary    = session.HumanBinary
	InstalledTag   = session.InstalledTag
	LoadConfig     = session.LoadConfig
	NewRealBackend = session.NewRealBackend
	NewRunner      = session.NewRunner
	ParseTheme     = session.ParseTheme
	Plural         = session.Plural
	ReadTracks     = session.ReadTracks
	SaveConfig     = session.SaveConfig
	SongOrder      = session.SongOrder
	TileTitle      = session.TileTitle
	TrackMoves     = session.TrackMoves
	// lower-case spellings the window code used before the split
	humanBinary    = session.HumanBinary
	installedTag   = session.InstalledTag
	plural         = session.Plural
	tileTitle      = session.TileTitle
	artistPicKey   = session.ArtistPicKey
	on             = session.On
	onPtr          = session.OnPtr
	firstLine      = session.FirstLine
	albumArtist    = session.AlbumArtist
	nOf            = session.NOf
	musicViews     = session.MusicViews
	albumRoot      = session.AlbumRoot
	discCount      = session.DiscCount
	clock          = session.Clock
	viewKey        = session.ViewKey
	artistSortKey  = session.ArtistSortKey
	viewFromKey    = session.ViewFromKey
	tabKey         = session.TabKey
	tabFromKey     = session.TabFromKey
	songTracks     = session.SongTracks
	songsFromScan  = session.SongsFromScan
	rollUp         = session.RollUp
	lowResSub      = session.LowResSub
	albumStatus    = session.AlbumStatus
	albumFacts     = session.AlbumFacts
	emitWriter     = session.EmitWriter
	scanBackups    = session.ScanBackups
	versionLess    = session.VersionLess
	titleFromName  = session.TitleFromName
	AlbumsFromPlan = session.AlbumsFromPlan
)
