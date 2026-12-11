package rules

import (
	"fmt"
	"path/filepath"

	"github.com/Feng6611/muster/internal/model"
	messages "github.com/Feng6611/muster/internal/report"
)

func UndoAction(record model.HistoryEntry, evidence string) model.Action {
	action := model.Action{
		UndoID: record.ID, UnitID: record.UnitID, Action: record.Undo.Action,
		Path: record.Before.Path, Before: record.Before, Evidence: evidence,
		Risk: "medium", RequiresTTY: true, Argv: record.Undo.Argv,
	}
	switch action.Action {
	case "restore-unit":
		// Older journal records carry no risk evidence. Their undo still
		// requires the same interactive confirmation as before.
		if record.Action == "uninstall-unit" && record.Risk == "low" {
			action.Risk, action.RequiresTTY = "low", false
		}
		if len(action.Argv) > 0 && filepath.Base(action.Argv[0]) == "brew" {
			action.Reasons = []string{fmt.Sprintf(messages.BrewReinstall, record.Before.Version)}
		}
	case "restore-rc", "restore-trash":
		action.Undo = record.Undo
		if action.Action == "restore-rc" && evidence != record.Undo.EditedHash {
			action.Reasons = []string{messages.UndoLineOnly}
		}
	}
	return action
}
