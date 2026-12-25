package client

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/komari-monitor/komari/cmd/flags"
	"github.com/komari-monitor/komari/database/dbcore"
	"github.com/komari-monitor/komari/internal/config"
	"github.com/komari-monitor/komari/internal/metricstore"
	v2 "github.com/komari-monitor/komari/protocol/v2"
	agent_runtime "github.com/komari-monitor/komari/web/agent"
)

func isOnlineUUID(uuid string) bool {
	for _, id := range agent_runtime.GetAllOnlineUUIDs() {
		if id == uuid {
			return true
		}
	}
	return false
}

func TestHandleV2RPCReportPresenceMatchesTransport(t *testing.T) {
	flags.DatabaseType = "sqlite"
	flags.DatabaseFile = "file:v2_basic_info_geoip?mode=memory&cache=shared"
	_ = dbcore.GetDBInstance()

	if err := config.SetMany(map[string]any{
		metricstore.MetricDBDriverKey: "sqlite",
		metricstore.MetricDBDSNKey:    filepath.Join(t.TempDir(), "metrics.db"),
	}); err != nil {
		t.Fatalf("configure metric store: %v", err)
	}
	if err := metricstore.InitializeStore(); err != nil {
		t.Fatalf("initialize metric store: %v", err)
	}
	t.Cleanup(func() {
		_ = metricstore.CloseStoreContext(context.Background())
	})

	const uuid = "presence-transport-test-node"
	t.Cleanup(func() {
		clearPostPresence(uuid)
		agent_runtime.DeleteLatestReport(uuid)
		agent_runtime.DeleteConnectedClients(uuid)
	})

	req := v2.Request{
		JSONRPC: v2.Version,
		ID:      "report-1",
		Method:  v2.MethodAgentReport,
		Params: map[string]any{
			"report": map[string]any{
				"cpu": map[string]any{"usage": 12.5},
			},
		},
	}

	// WebSocket transport (allowWait=false) must NOT create a POST presence timer.
	resp := handleV2RPC(uuid, req, false, "203.0.113.10")
	if resp.Error != nil {
		t.Fatalf("ws report failed: %+v", resp.Error)
	}
	postPresenceMu.Lock()
	_, wsHasPostState := postPresenceStates[uuid]
	postPresenceMu.Unlock()
	if wsHasPostState {
		t.Fatal("WebSocket agent.report unexpectedly registered POST presence state")
	}
	if isOnlineUUID(uuid) {
		t.Fatal("WebSocket agent.report marked node online without an active WebSocket connection")
	}

	// HTTP POST transport (allowWait=true) MUST refresh POST presence.
	resp = handleV2RPC(uuid, req, true, "203.0.113.10")
	if resp.Error != nil {
		t.Fatalf("post report failed: %+v", resp.Error)
	}
	postPresenceMu.Lock()
	_, postHasState := postPresenceStates[uuid]
	postPresenceMu.Unlock()
	if !postHasState {
		t.Fatal("HTTP POST agent.report did not register POST presence state")
	}
	if !isOnlineUUID(uuid) {
		t.Fatal("HTTP POST agent.report did not mark node online")
	}

	// Transitioning back to WebSocket clears lingering POST presence immediately.
	clearPostPresence(uuid)
	postPresenceMu.Lock()
	_, stillHasState := postPresenceStates[uuid]
	postPresenceMu.Unlock()
	if stillHasState {
		t.Fatal("clearPostPresence left stale POST presence entry")
	}
	if isOnlineUUID(uuid) {
		t.Fatal("clearPostPresence left node marked online via POST presence")
	}
}
