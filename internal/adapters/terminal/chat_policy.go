// Owns private, host-side chat permission choices and command execution receipts.
// A tracked command gets its own terminal and cannot replay after a host restart.
package terminal

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func chatPermission(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "permission"))
	if os.IsNotExist(err) {
		return "read-only", nil
	}
	if err != nil {
		return "", err
	}
	if string(data) == "always-ask" || string(data) == "yolo" {
		return string(data), nil
	}
	return "read-only", nil
}

func setChatPermission(dir, mode string) error {
	if mode != "read-only" && mode != "always-ask" && mode != "yolo" {
		return errors.New("unsupported agent permission")
	}
	err := os.MkdirAll(dir, 0700)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "permission"), []byte(mode), 0600)
}

type commandReceipt struct {
	Environment string `json:",omitempty"`
	Terminal    string
	Command     string
	Deadline    time.Time
}

func commandStatus(dir string, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	var v domain.WorkspaceView
	data, err := os.ReadFile(filepath.Join(dir, "command.json"))
	if err != nil {
		return v, err
	}
	var receipt commandReceipt
	err = json.Unmarshal(data, &receipt)
	if err != nil || receipt.Terminal != q.RelatedRun || receipt.Command != q.Argument || (!q.Deadline.IsZero() || q.Action != "terminal-result") && !receipt.Deadline.Equal(q.Deadline) {
		return v, errors.New("command request changed")
	}
	v.ComparedBase = receipt.Environment
	v.TerminalDeadline = receipt.Deadline
	screen, err := os.ReadFile(filepath.Join(dir, "screen"))
	if err == nil {
		v.Report = string(screen)
	}
	status, err := os.ReadFile(filepath.Join(dir, "exit"))
	if err == nil {
		v.Detail = string(status)
	} else if os.IsNotExist(err) {
		v.Detail = "Outcome unknown after interruption"
	} else {
		return v, err
	}
	return v, nil
}

func saveCommand(dir string, q domain.WorkspaceRequest) error {
	data, err := json.Marshal(commandReceipt{Terminal: q.RelatedRun, Command: q.Argument, Deadline: q.Deadline, Environment: q.Bindings.Mode})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "command.json"), data, 0600)
}

func exactRulesDir(chat, device string) string {
	return filepath.Join(chat, fmt.Sprintf("allow-%x", sha256.Sum256([]byte(device))))
}

func chatPermissions(chat, device string) (domain.WorkspaceView, error) {
	mode, err := chatPermission(chat)
	selected, _ := os.ReadFile(selectionFile(chat, device))
	v := domain.WorkspaceView{Detail: mode, Text: string(selected)}
	if err != nil || mode != "always-ask" {
		return v, err
	}
	rules, err := os.ReadDir(exactRulesDir(chat, device))
	if os.IsNotExist(err) {
		return v, nil
	}
	for _, rule := range rules {
		v.Choices = append(v.Choices, domain.WorkspaceChoice{ID: rule.Name()})
	}
	return v, err
}

func commandAllowed(chat, device string, q domain.WorkspaceRequest) bool {
	mode, err := chatPermission(chat)
	if err != nil {
		return false
	}
	switch q.Action {
	case "terminal-repeat-command":
		_, err = os.Stat(filepath.Join(exactRulesDir(chat, device), domain.TerminalCommandKey(q.RelatedRun, q.Argument)))
		return mode == "always-ask" && !q.Approved && err == nil
	case "terminal-remember-command":
		return mode == "always-ask" && q.Approved
	default:
		return mode == "always-ask" && q.Approved || mode == "yolo" && !q.Approved
	}
}

func selectionFile(chat, device string) string {
	return filepath.Join(chat, fmt.Sprintf("selected-%x", sha256.Sum256([]byte(device))))
}

// A callback saved before the global host-shell migration can read its original receipt.
func legacyCommandResult(root, user, device string, q domain.WorkspaceRequest) (domain.WorkspaceView, bool, error) {
	var v domain.WorkspaceView
	chat := filepath.Join(root, q.ProjectID, user, "chats", q.Thread)
	job := filepath.Join(chat, "jobs", q.ID)
	_, err := os.Stat(job)
	if os.IsNotExist(err) {
		return v, false, nil
	}
	if err != nil || !canAccessShell(filepath.Join(chat, q.RelatedRun), device) {
		return v, true, os.ErrPermission
	}
	v, err = commandStatus(job, q)
	return v, true, err
}
