// Offers offline owner setup for unattended workers, using the same node lock and key workflow.
// Python's getpass reads passwords directly from the controlling terminal.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/app"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"github.com/cjtrowbridge/apparat/internal/platform"
)

const terminalDialog = `
import base64,getpass,json,os,sys,warnings
warnings.simplefilter("error",getpass.GetPassWarning)
from pathlib import Path
r=json.load(sys.stdin)
def ask():
    op=r['Op']
    if op=='available':return None
    with open('/dev/tty','w') as tty, open('/dev/tty','r') as source:
        def prompt(text):
            tty.write(text+' ')
            tty.flush()
            return source.readline().rstrip('\n')
        tty.write(r['Title']+'\n'+r['Message']+'\n')
        if op=='text':return prompt('Hostname:') or None
        if op=='password':return getpass.getpass('Password: ',stream=tty) or None
        if op=='choose':
            for i,choice in enumerate(r['Options'],1):tty.write(str(i)+'. '+choice+'\n')
            selection=prompt('Choose a number, or press Enter to cancel:')
            if selection.isdigit() and 0<int(selection)<=len(r['Options']):return r['Options'][int(selection)-1]
        if op=='file':
            with open(Path(prompt('Private key file:')).expanduser(),'rb') as f:data=f.read(16385)
            if len(data)<=16384:return base64.b64encode(data).decode()
        if op=='save':
            with open(Path(prompt('New backup path:')).expanduser(),'xb',opener=lambda p,f:os.open(p,f,0o600)) as out:out.write(base64.b64decode(r['Value']))
            return ''
try:print(json.dumps(ask()))
except (EOFError,OSError,KeyboardInterrupt,getpass.GetPassWarning):print('null')
`

func setupIdentity(args []string) int {
	generate := len(args) > 0 && args[0] == "--generate-if-missing"
	change := len(args) > 0 && args[0] == "--change-password"
	if generate || change {
		args = args[1:]
	}
	cfg, err := config.Load(config.Options{Args: args, DefaultMode: config.ModeHeadless, BinaryName: "apparatd"})
	if err != nil {
		return 2
	}
	lock, err := platform.Acquire(cfg.RootDir, "apparatd", "identity setup")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Stop the active node before offline identity setup.")
		return 1
	}
	defer func() {
		_ = lock.Close()
	}()
	session := identity.NewSession(cfg.IdentityDir)
	defer session.Lock()
	dialog := func(packet string) string {
		cmd := exec.CommandContext(context.Background(), "/usr/bin/python3", "-I", "-c", terminalDialog)
		cmd.Stdin = strings.NewReader(packet)
		out, err := cmd.Output()
		if err != nil {
			return "null"
		}
		return string(out)
	}
	if change {
		err := session.ChangePassword(dialog)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Device password unchanged.", err)
			return 1
		}
		fmt.Println("Device password changed. Existing recovery copies still use their original passwords.")
		return 0
	}
	if !session.SetupHostname(dialog) {
		fmt.Fprintln(os.Stderr, "Set a recognizable device hostname with apparatd identity-setup from a terminal.")
		return 1
	}
	if generate {
		if session.State() != "missing" {
			fmt.Fprintln(os.Stderr, "A device identity already exists or needs recovery.")
			return 1
		}
		err = session.Install(nil, "", "plain", "", "", true)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Could not create device identity.")
			return 1
		}
		fmt.Println("Created worker identity", identity.Fingerprint(session.Public()))
		return 0
	}
	fresh := session.State() == "missing"
	session.Setup(dialog)
	state := session.State()
	fmt.Println("Node identity:", state)
	if state != "unlocked" {
		fmt.Fprintln(os.Stderr, "Identity setup incomplete. Retry with the original key or unlock method.")
		return 1
	}
	if fresh {
		return setupNetworks(cfg, nil)
	}
	return 0
}

func userFingerprint() int {
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless})
	if err == nil {
		var pin string
		pin, err = identity.NewPersonal(filepath.Join(cfg.RootDir, "user-identity")).StoredFingerprint()
		if err == nil {
			fmt.Println(pin)
			return 0
		}
	}
	fmt.Fprintln(os.Stderr, "Cannot identify the installing admin:", err)
	return 1
}

func trustHost(args []string) int {
	reserve := len(args) == 2 && args[0] == "--install"
	if reserve {
		args = args[1:]
	}

	if len(args) > 1 {
		fmt.Fprintln(os.Stderr, "Usage: apparatd trust-host [--install] [OWNER_FINGERPRINT]")
		return 2
	}
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless})
	if err != nil {
		return 1
	}
	pin, err := identity.DeviceFingerprint(cfg.IdentityDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("Worker fingerprint:", pin)
	if len(args) == 0 {
		return 0
	}
	ctx := context.Background()
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err == nil {
		defer func() {
			_ = db.Close()
		}()
		if reserve {
			err = db.ReserveOwner(ctx, pin, args[0])
		} else {
			err = db.ConfirmOwner(ctx, pin, args[0])
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("Confirmed owner fingerprint:", args[0])
	return 0
}

func workspaceAccess(args []string) int {
	if len(args) == 1 && args[0] == "trial" {
		return workspaceTrial()
	}
	if len(args) == 1 && args[0] == "--help" {
		fmt.Println("apparatd workspace-access trial | status PROJECT_ID USER_FINGERPRINT | grant|revoke PROJECT_ID USER_FINGERPRINT SCOPE")
		fmt.Println("Trial registers a disposable checkout on this initialized worker. It deletes the trial on Enter, disconnect, interrupt or after 30 minutes. Use synthetic data only.")
		return 0
	}
	status := len(args) == 3 && args[0] == "status"
	if !status && (len(args) != 4 || (args[0] != "grant" && args[0] != "revoke")) {
		fmt.Fprintln(os.Stderr, "Usage: apparatd workspace-access status PROJECT_ID USER_FINGERPRINT")
		fmt.Fprintln(os.Stderr, "Usage: apparatd workspace-access grant|revoke PROJECT_ID USER_FINGERPRINT tasks|terminal-view|terminal-control|host-account")
		return 2
	}
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless})
	if err != nil {
		return 1
	}
	ctx := context.Background()
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err == nil {
		defer func() {
			_ = db.Close()
		}()
		if status {
			var scopes []string
			scopes, err = db.WorkspaceScopes(ctx, args[1], args[2])
			if err == nil {
				if len(scopes) == 0 {
					fmt.Println("Registered checkout. No effective permissions for this user.")
				} else {
					fmt.Println("Effective checkout permissions:", strings.Join(scopes, ", "))
				}
				return 0
			}
		} else {
			err = db.WorkspaceGrant(ctx, args[1], args[2], args[3], args[0] == "grant")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("Workspace access updated")
	return 0
}

// First-install selection runs before the worker starts accepting connections.
func setupNetworks(cfg config.Config, names []string) int {
	// Offline identity setup can precede the first daemon start. Only an
	// initialized identity may bootstrap storage in a previously unused root.
	dir := filepath.Dir(cfg.DatabasePath)
	_, statErr := os.Stat(dir)
	if os.IsNotExist(statErr) && identity.Classify(cfg.IdentityDir) == identity.StatusReady {
		statErr = os.Mkdir(dir, 0700)
	}
	if statErr != nil {
		fmt.Fprintln(os.Stderr, "Check the node identity and runtime data directory before network setup.")
		return 1
	}
	ctx := context.Background()
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err == nil {
		err = db.Migrate(ctx)
		_ = db.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot initialize network settings. Check the runtime database and retry network-setup.")
		return 1
	}
	cmd := discovery.Command(ctx, append([]string{"setup-networks", cfg.DatabasePath}, names...)...)
	cmd.Stderr = os.Stderr
	if cmd.Run() != nil {
		fmt.Fprintln(os.Stderr, "Use apparatd network-setup INTERFACE... or network-setup none")
		return 1
	}
	return 0
}

func workspaceTrial() int {
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd"})
	if err != nil {
		return 2
	}
	info, err := os.Stat(cfg.DatabasePath)
	if err != nil || !info.Mode().IsRegular() {
		fmt.Fprintln(os.Stderr, "An initialized Apparat worker is required.")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot open the worker database.")
		return 1
	}
	defer func() {
		_ = db.Close()
	}()
	err = app.WorkspaceTrial(ctx, db, cfg.CacheDir, func(name string) {
		fmt.Println(name, "ready. Synthetic data only. Press Enter to remove this trial. Expires in 30 minutes.")
		go func() {
			var line [1]byte
			_, _ = os.Stdin.Read(line[:])
			cancel()
		}()
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Workspace trial failed. Inspect the worker catalog and trial cache before retrying.")
		return 1
	}
	fmt.Println("Trial registration and checkout removed.")
	return 0
}

func requestDevice(args []string) int {
	if len(args) == 0 || args[0] == "--help" {
		fmt.Println("apparatd request-device fingerprint [--runtime-dir PATH]")
		fmt.Println("apparatd request-device relay|identity ADMIN_HOST ADMIN_DEVICE_PIN [--runtime-dir PATH]")
		fmt.Println("Use a stopped installation with its own unlocked device key. The enrolled administrator has five minutes to respond on Cluster. Relay stores a public routing grant only. Identity requires a recovery password here. After an interrupted local save, retry identity with the original sender and device. The owner must approve again.")
		return 0
	}
	mode := args[0]
	args = args[1:]
	var host, pin string
	if mode != "fingerprint" {
		if len(args) < 2 || mode != "relay" && mode != "identity" {
			return 2
		}
		host, pin = args[0], args[1]
		args = args[2:]
	}
	cfg, err := config.Load(config.Options{Args: args, DefaultMode: config.ModeHeadless, BinaryName: "apparatd"})
	if err != nil {
		return 2
	}
	fingerprint, err := identity.DeviceFingerprint(cfg.IdentityDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Initialize the device key first.")
		return 1
	}
	if mode == "fingerprint" {
		fmt.Println(fingerprint)
		return 0
	}
	fmt.Println("Requesting", mode, "for device", fingerprint, "— review on Cluster within five minutes.")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	err = app.RequestDevice(ctx, cfg, mode, host, pin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Enrollment failed. Check the installation, keyring, administrator pin, connection and decision. If identity saving was interrupted, resolve any worker name conflict and retry with the same sender. Preserve the identity files.")
		return 1
	}
	fmt.Println("Device enrollment saved. Network selection is separate.")
	return 0
}
