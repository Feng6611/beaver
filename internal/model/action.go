package model

type Before struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

type RCLocation struct {
	Path string
	Line int
}

type RCEdit struct {
	Line      int          `json:"line"`
	Text      string       `json:"text"`
	Reason    string       `json:"reason"`
	Directory string       `json:"directory"`
	Digest    string       `json:"-"`
	Earlier   []RCLocation `json:"-"`
}

type Undo struct {
	Action     string   `json:"action"`
	Argv       []string `json:"argv,omitempty"`
	BackupPath string   `json:"backup_path,omitempty"`
	TrashPath  string   `json:"trash_path,omitempty"`
	EditedHash string   `json:"edited_hash,omitempty"`
	Marker     string   `json:"marker,omitempty"`
	Original   string   `json:"original,omitempty"`
	Origin     string   `json:"origin,omitempty"`
	Identity   string   `json:"identity,omitempty"`
}

type HistoryEntry struct {
	RolledBack       bool     `json:"-"`
	RollbackFailed   bool     `json:"-"`
	JournalUncertain bool     `json:"-"`
	Schema           int      `json:"schema"`
	ID               string   `json:"id"`
	Time             string   `json:"time"`
	CommandLine      []string `json:"command_line"`
	Action           string   `json:"action"`
	UnitID           string   `json:"unit_id"`
	Argv             []string `json:"argv"`
	Before           Before   `json:"before"`
	Status           string   `json:"status"`
	Risk             string   `json:"risk,omitempty"`
	Undo             Undo     `json:"undo"`
	OutputTail       string   `json:"output_tail"`
	UndoID           string   `json:"undo_id,omitempty"`
}

type Managers struct {
	Brew, Mas string
	NPM       map[string]string
}

type Update struct {
	Name               string `json:"name"`
	Kind               string `json:"kind"`
	Scope              string `json:"scope,omitempty"`
	UnitID             string `json:"unit_id"`
	Path               string `json:"path,omitempty"`
	Current            string `json:"current"`
	Latest             string `json:"latest,omitempty"`
	Tap                string `json:"tap,omitempty"`
	Change             string `json:"change,omitempty"`
	Blocked            string `json:"blocked,omitempty"`
	Selected           bool   `json:"selected"`
	InstalledOnRequest *bool  `json:"installed_on_request,omitempty"`
	NodeVersion        string `json:"node_version,omitempty"`
}

type UpdateGroup int

const (
	Upgradable UpdateGroup = iota
	MajorUpdate
	BlockedUpdate
)

func (u Update) Group() UpdateGroup {
	switch {
	case u.Blocked != "":
		return BlockedUpdate
	case u.Change == "major":
		return MajorUpdate
	default:
		return Upgradable
	}
}

func (u Update) DirectInstall() bool {
	return u.Kind != "brew-formula" || u.InstalledOnRequest != nil && *u.InstalledOnRequest
}

func (u Update) IsNodeHelper() bool {
	return u.Kind == "npm-global" && (u.Name == "npm" || u.Name == "npx" || u.Name == "corepack")
}
