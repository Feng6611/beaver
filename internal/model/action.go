package model

type Before struct {
	Version string `json:"version"`
	Path    string `json:"path"`
}

type RCEdit struct {
	Line      int    `json:"line"`
	Text      string `json:"text"`
	Reason    string `json:"reason"`
	Directory string `json:"directory"`
	Digest    string `json:"-"`
}

type Undo struct {
	Action     string   `json:"action"`
	Argv       []string `json:"argv,omitempty"`
	BackupPath string   `json:"backup_path,omitempty"`
	TrashPath  string   `json:"trash_path,omitempty"`
	EditedHash string   `json:"edited_hash,omitempty"`
	Marker     string   `json:"marker,omitempty"`
	Original   string   `json:"original,omitempty"`
	Identity   string   `json:"identity,omitempty"`
}

type HistoryEntry struct {
	Schema      int      `json:"schema"`
	ID          string   `json:"id"`
	Time        string   `json:"time"`
	CommandLine []string `json:"command_line"`
	Action      string   `json:"action"`
	UnitID      string   `json:"unit_id"`
	Argv        []string `json:"argv"`
	Before      Before   `json:"before"`
	Status      string   `json:"status"`
	Undo        Undo     `json:"undo"`
	OutputTail  string   `json:"output_tail"`
	UndoID      string   `json:"undo_id,omitempty"`
}

type Managers struct {
	Brew, Mas string
	NPM       map[string]string
}
