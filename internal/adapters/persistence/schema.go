// Owns ordered forward migrations including transitional development tables.
// The original Phase 3 SQL bytes remain unchanged to preserve its checksum.
package persistence

import (
	"context"
	"strings"
)

const phase3Schema = `
CREATE TABLE IF NOT EXISTS local_runtime (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at_ms INTEGER NOT NULL
);
`
const legacySchema = `
CREATE TABLE IF NOT EXISTS cluster_devices (id TEXT PRIMARY KEY, profile_json TEXT NOT NULL, signature TEXT NOT NULL, updated_at_ms INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS cluster_changes (sequence INTEGER PRIMARY KEY AUTOINCREMENT, device_id TEXT NOT NULL, kind TEXT NOT NULL, created_at_ms INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS cluster_cursors (name TEXT PRIMARY KEY, sequence INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS messages (id TEXT PRIMARY KEY, direction TEXT NOT NULL, payload TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, next_attempt_ms INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS replay_seen (id TEXT PRIMARY KEY, seen_at_ms INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS event_cursors (name TEXT PRIMARY KEY, cursor TEXT NOT NULL);
`
const serviceSchema = `
CREATE TABLE services (id TEXT PRIMARY KEY, name TEXT NOT NULL, driver TEXT NOT NULL, enabled INTEGER NOT NULL, fail INTEGER NOT NULL, revision INTEGER NOT NULL);
CREATE TABLE service_observations (service_id TEXT PRIMARY KEY REFERENCES services(id) ON DELETE CASCADE, revision INTEGER NOT NULL, at_ms INTEGER NOT NULL, healthy INTEGER NOT NULL, safe_error TEXT NOT NULL);
CREATE TABLE service_capabilities (service_id TEXT NOT NULL REFERENCES services(id) ON DELETE CASCADE, id TEXT NOT NULL, workload TEXT NOT NULL, PRIMARY KEY(service_id,id));
`

var migrations = []Migration{
	{Version: 1, Name: "phase3_core", SQL: phase3Schema},
	{Version: 2, Name: "transitional_repositories", SQL: legacySchema},
	{Version: 3, Name: "local_services", SQL: serviceSchema},
	{Version: 4, Name: "local_preferences", SQL: preferencesSchema},
	{Version: 5, Name: "tab_placement", SQL: "ALTER TABLE preferences ADD COLUMN placement TEXT NOT NULL DEFAULT 'top'"},
	{Version: 6, Name: "local_project_registry", SQL: projectsSchema},
	{Version: 7, Name: "local_workspaces", SQL: workspaceSchema},
	{Version: 8, Name: "spoken_choices", SQL: "ALTER TABLE preferences ADD COLUMN spoken_choices INTEGER NOT NULL DEFAULT 0"},
	{Version: 9, Name: "personal_device_bindings", SQL: personalSchema},
	{Version: 10, Name: "worker_claims", SQL: claimSchema},
	{Version: 11, Name: "cluster_policy", SQL: policySchema},
	{Version: 12, Name: "claim_receipts", SQL: claimReceiptSchema},
	{Version: 13, Name: "device_revocations", SQL: admissionSchema},
	{Version: 14, Name: "pool_task_queue", SQL: queueSchema},
	{Version: 15, Name: "device_hostnames", SQL: "ALTER TABLE cluster_devices_authorized ADD COLUMN hostname TEXT NOT NULL DEFAULT ''"},
	{Version: 16, Name: "worker_replicas", SQL: replicaSchema},
	{Version: 17, Name: "pool_device_directory", SQL: directorySchema},
	{Version: 18, Name: "cluster_device_names", SQL: "CREATE TABLE cluster_device_names(cluster TEXT NOT NULL REFERENCES worker_cluster(cluster),device TEXT NOT NULL,name TEXT NOT NULL,PRIMARY KEY(cluster,device))"},
	{Version: 19, Name: "worker_only_pool_directory", SQL: "UPDATE view_revision SET revision=revision+1"},
	{Version: 20, Name: "remote_workspace_access", SQL: remoteWorkspaceSchema},
	{Version: 21, Name: "chat_model_choices", SQL: modelSchema},
	{Version: 22, Name: "retire_personal_pool_view", SQL: "UPDATE view_revision SET revision=revision+1"},
	{Version: 23, Name: "distributed_inference_jobs", SQL: inferenceSchema},
	{Version: 24, Name: "chat_inference_outbox", SQL: chatWorkSchema},
	{Version: 25, Name: "global_session_artifacts", SQL: globalSchema},
	{Version: 26, Name: "planning_outbox", SQL: planningOutboxSchema},
	{Version: 27, Name: "inference_publication_cursors", SQL: "ALTER TABLE chat_packets ADD COLUMN admitted INTEGER NOT NULL DEFAULT 0; ALTER TABLE global_chats ADD COLUMN markdown_revision INTEGER NOT NULL DEFAULT 0;"},
	{Version: 28, Name: "automatic_inference_membership", SQL: inferenceMembershipSchema},
	{Version: 29, Name: "pending_planning_revisions", SQL: `CREATE INDEX pending_planning_revisions ON global_chats(user,session,revision) WHERE pending=0 AND json_extract(body,'$.Turns[#-1].Reply')='' AND json_extract(body,'$.Turns[#-1].Stopped')='';`},
	{Version: 30, Name: "member_hardware_capacity", SQL: `ALTER TABLE cluster_devices_authorized ADD COLUMN hardware BLOB;
ALTER TABLE claimed_workers ADD COLUMN hardware BLOB;`},
	{Version: 31, Name: "last_worker_inventory", SQL: `ALTER TABLE claimed_workers ADD COLUMN inventory BLOB; ALTER TABLE claimed_workers ADD COLUMN heard INTEGER NOT NULL DEFAULT 0;`},
	{Version: 32, Name: "device_inference_usage", SQL: usageSchema},
	{Version: 33, Name: "chat_terminal_callbacks", SQL: terminalCallbacksSchema},
	{Version: 34, Name: "executor_model", SQL: "ALTER TABLE inference_jobs ADD COLUMN served_model BLOB"},
	{Version: 35, Name: "session_titles", SQL: sessionTitleSchema},
	{Version: 36, Name: "planning_host_checks", SQL: planningChecksSchema},
	{Version: 37, Name: "restore_interrupted_chat_work", SQL: restoreInterruptedChatWork},
	{Version: 38, Name: "chat_generation_cancellation", SQL: "CREATE TABLE generation_cancel(owner TEXT,user TEXT,job TEXT,PRIMARY KEY(owner,user,job))"},
	{Version: 39, Name: "inference_completion_times", SQL: completionTimeSchema},
	{Version: 40, Name: "thinking_defaults", SQL: `ALTER TABLE preferences ADD COLUMN thinking TEXT NOT NULL DEFAULT '"medium"';
    ALTER TABLE worker_cluster ADD COLUMN thinking TEXT NOT NULL DEFAULT '';
    ALTER TABLE worker_cluster ADD COLUMN thinking_revision INTEGER NOT NULL DEFAULT 0;`},
	{Version: 41, Name: "successful_device_completions", SQL: "DROP TRIGGER completed_inference_usage; DELETE FROM inference_usage;" + strings.ReplaceAll(populateUsage, "NOT IN ('error','indeterminate')", "IN ('stop','length','tool_calls')")},
	{Version: 42, Name: "worker_participation", SQL: participationSchema},
	{Version: 43, Name: "refresh_participation_directory", SQL: "UPDATE view_revision SET revision=revision+1"},
}

func (db *DB) Migrate(ctx context.Context) error {
	err := db.ApplyMigrations(ctx, migrations)
	if err != nil {
		return err
	}
	err = db.loadPolicyHeads(ctx)
	if err != nil {
		return err
	}
	err = db.loadQueueHeads(ctx)
	if err != nil {
		return err
	}
	db.policyMu.Lock()
	defer db.policyMu.Unlock()
	return db.refreshViewRevision(ctx)
}
