// Describe local administration before configuration, enrollment or service access.
// An operator asking for usage must never open the node store or edit a grant.
package main

import (
	"fmt"
	"io"
	"slices"
)

func administrativeHelp(args []string, out io.Writer) bool {
	if len(args) < 2 || (!slices.Contains(args[1:], "--help") && !slices.Contains(args[1:], "-h")) {
		return false
	}
	var synopsis, operation string
	switch args[0] {
	case "desktop-status":
		synopsis = "[--runtime-dir ABSOLUTE_PATH]"
		operation = "Query the running Linux owner as its local account. Check the JSON PID, version, lock and transit state. Check the runtime path and service if unavailable."
	case "prepare-upgrade":
		synopsis = "[--runtime-dir ABSOLUTE_PATH]"
		operation = "Ask the running Linux owner to drain and exit. Close clients and finish active work before retrying a deferred upgrade. Verify service exit before switching packages."
	case "identity-setup":
		synopsis = "[--generate-if-missing | --change-password] [--runtime-dir ABSOLUTE_PATH]"
		operation = "Stop the node and run in the service account terminal. Use --change-password for an existing password-protected device key. Enter the current and replacement passwords only at the hidden prompts. For ordinary setup review the hostname, key and first network selection. The generation flag creates an unprotected worker key only when missing. Incomplete key setup or failed unlock exits nonzero. If only network selection failed, run network-setup on the same root."
	case "initialize-worker":
		synopsis = "--runtime-dir NEW_ABSOLUTE_PATH < worker.json"
		operation = "On Linux, initialize an unattended worker from version 1 JSON in a new private root. Check the hostname, owner and explicit interface list before retrying."
	case "trust-host":
		synopsis = "[--install] [OWNER_FINGERPRINT]"
		operation = "Print the local worker fingerprint. An owner argument confirms trust. With --install and an owner, reserve first ownership instead. Compare both fingerprints independently before changing trust."
	case "user-fingerprint":
		operation = "Read the stored public user fingerprint on the installing console. Complete personal setup first."
	case "network-setup":
		synopsis = "[INTERFACE... | none]"
		operation = "Choose incoming and transit grants on first Linux setup. Omit names to use a terminal or choose none for client only. Existing settings are preserved. Verify with api-list."
	case "api-list":
		operation = "Print available, granted, enabled and transit profile keys as JSON on the Linux worker. Check the selected runtime and current interfaces if a rule is missing."
	case "api-grant":
		synopsis = "RULE"
		operation = "Enable one available incoming profile from api-list. Keep active grants. Disabled profiles remain off unless named. Use the interface selector for new transit permission."
	case "api-revoke":
		synopsis = "RULE"
		operation = "Remove one saved incoming profile and its transit grant. Check api-list first and keep a separate management path."
	case "api-disable":
		operation = "Disable incoming and transit listeners. Retain saved incoming names for review. Keep a separate management path and verify with api-list."
	case "updates-status":
		operation = "Read Linux worker update policy, last attempt, next check and pending request as JSON."
	case "updates-enable", "updates-disable":
		operation = "Change automatic Linux worker updates. Verify with updates-status. A manual install request is independent."
	case "updates-check":
		operation = "Queue a Linux worker update check and eligible installation even if automatic updates are disabled. Check work and peer availability and follow updates-status."
	default:
		return false
	}
	_, _ = fmt.Fprintf(out, "apparatd %s %s\n%s\n", args[0], synopsis, operation)
	return true
}
