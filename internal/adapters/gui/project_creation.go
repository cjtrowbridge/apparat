//go:build gui

// Creates an offline project and selects its registered workspace on success.
// GitHub clone previews share the same destination controls.
package gui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func clonePreview(dest, account string) string {
	if account == "" {
		account = "public access"
	}
	return fmt.Sprintf("Clone to %s (%s)", dest, account)
}

func (g *Game) projectDestination(parent, repo string) (string, error) {
	if strings.HasPrefix(parent, "content://") {
		return projectLocation(parent) + "/" + repo[strings.IndexByte(repo, '/')+1:], nil
	}
	return projectgit.Destination(g.runtimeInfo.RuntimePath, parent, repo)
}

const newRepoForm hud.ContentKind = "new-project"

var projectEntrySections = [...]hud.Section{
	{Title: "Project repos", SelectorKind: hud.SelectorHeading, Description: "Working trees on this device and connected workers."},
	{Title: "New Project", ContentKind: newRepoForm, SelectorColor: "#36ad9c"},
}

func (g *Game) projectFolder(c *widget.Container, label string, value *string, optional bool) widget.Focuser {
	field := g.projectField(c, label, value)
	if optional && *value != "" {
		g.projectButton(c, "Use default repo location", func() {
			*value = ""
			g.projects.message = ""
			g.layoutDirty = true
		})
	}
	g.projectButton(c, "Choose folder…", func() {
		g.projectWork(func(ctx context.Context) projectResult {
			var path string
			picker := g.runtimeInfo.ProjectPicker
			if picker != nil {
				path = picker.ChooseFolder()
			} else {
				cmd := exec.CommandContext(ctx, "zenity", "--file-selection", "--directory")
				cmd.Env = append(os.Environ(), "GTK_USE_PORTAL=1")
				out, err := cmd.Output()
				if err != nil {
					return projectResult{message: "Folder selection closed or unavailable. You can enter a path."}
				}
				path = strings.TrimSpace(string(out))
			}
			return projectResult{applyField: func() {
				if path != "" {
					*value = path
				}
			}}
		})
	})
	return field
}

func (g *Game) projectAccount(c *widget.Container, value *string) {
	if runtime.GOOS != "android" {
		g.hostAccountPicker(c, "local", value)
		g.projectButton(c, "Use as device default", func() {
			account := *value
			g.changeProjects(func(ctx context.Context) error {
				return g.projects.store.SetProjectDefault(ctx, account)
			})
		})
	}
}

func (g *Game) editProjectControls(c *widget.Container) {
	f := &g.projects
	g.projectFolder(c, "Registered repo folder", &f.editPath, false)
	g.projectAccount(c, &f.editAccount)
	g.projectButton(c, "Save registration", func() {
		id, path, account := f.editID, f.editPath, f.editAccount
		g.changeProjects(func(ctx context.Context) error {
			return f.store.StoreProject(ctx, id, path, account)
		})
	})
	g.projectButton(c, "Done editing", func() {
		f.editID = ""
		f.message = ""
		g.layoutDirty = true
	})
}

func (g *Game) hostAccountPicker(c *widget.Container, host string, value *string) {
	c.AddChild(g.formLabel("Credentials"))
	w := &g.projects.wizard
	if w.accountHost == host {
		selected := "Using public access without credentials."
		if *value != "" {
			selected = "Using the saved GitHub account @" + *value + "."
		}
		c.AddChild(g.formDescription(selected))
		if w.providerError != "" {
			c.AddChild(g.formDescription(w.providerError))
		}
		for _, p := range w.providers {
			if host != "local" && p.CanEnroll {
				c.AddChild(g.formDescription("Administrators of " + g.projectHostName(host) + " can use accounts added here to clone private repositories."))
			}
			reason, enrollment := credentialReasons(p)
			if reason != "" {
				c.AddChild(g.formDescription(p.Name + " · " + reason))
			}
			if enrollment != "" && w.enrollmentHelp == p.ID && host != "local" {
				c.AddChild(g.formDescription("Adding a new " + p.Name + " account on " + g.projectHostName(host) + ". " + enrollment))
			}
		}
	}
	for _, option := range g.accountOptions(host, value) {
		g.projectButton(c, option.label, option.run)
	}
}

// Workers predating EnrollmentReason placed this specific capability notice in Reason.
func credentialReasons(p domain.GitProvider) (string, string) {
	if p.ID == "github" && strings.HasPrefix(p.Reason, "Remote enrollment requires an unlocked Linux Secret Service") {
		return "", p.Reason
	}
	return p.Reason, p.EnrollmentReason
}

type accountOption struct {
	id, label string
	run       func()
}

func (g *Game) accountOptions(host string, value *string) []accountOption {
	revision := g.projects.wizard.accessRevision
	enabled := func() bool {
		return g.projects.pending == nil && (host == "local" || g.setupCurrent(host, revision))
	}
	if !enabled() {
		return nil
	}
	var options []accountOption
	add := func(id, label string, run func()) {
		options = append(options, accountOption{id, label, func() {
			if enabled() {
				run()
			}
		}})
	}
	w := &g.projects.wizard
	current := "Use no credentials"
	if *value != "" {
		current = "Use GitHub as @" + *value
	}
	if w.accountHost == host {
		current = "Refresh credential providers"
	}
	add("choose", current, func() {
		g.refreshProviders(host)
	})
	if w.accountHost != host {
		return options
	}
	selectAccount := func(name string) {
		*value = name
		w.accountHost = ""
		w.enrollmentHelp = ""
		w.providers = nil
		w.preview = domain.LocalProjectSetup{}
		g.layoutDirty = true
	}
	add("public", "Use no credentials", func() {
		selectAccount("")
	})
	for _, p := range w.providers {
		for _, name := range p.Accounts {
			add(p.ID+"-"+name, "Use "+p.Name+" as @"+name, func() {
				selectAccount(name)
			})
		}
		_, enrollment := credentialReasons(p)
		if host != "local" && !p.CanEnroll && enrollment != "" {
			add("enrollment-help-"+p.ID, "How to add a "+p.Name+" account on "+g.projectHostName(host), func() {
				w.enrollmentHelp = p.ID
				g.layoutDirty = true
			})
		}
		if p.CanInstall {
			add("install-"+p.ID, "Install "+p.Tool+" on "+g.projectHostName(host), func() {
				g.startHostOperation(host, domain.GitRequest{Provider: p.ID, Operation: "install"}, value)
			})
		}
		if p.Installed && (p.CanEnroll || host == "local" && runtime.GOOS != "android" && runtime.GOOS != "ios") {
			add("add-"+p.ID, "➕ Add "+p.Name+" account on "+g.projectHostName(host), func() {
				if host == "local" {
					g.projectWork(func(ctx context.Context) projectResult {
						err := projectgit.AddLocalAccount(ctx)
						if err != nil {
							return projectResult{message: "Use gh auth login on this device, then refresh."}
						}
						return projectResult{message: "Refresh to see saved accounts."}
					})
					return
				}
				g.startHostOperation(host, domain.GitRequest{Provider: p.ID, Operation: "enroll"}, value)
			})
		}
	}
	return options
}
