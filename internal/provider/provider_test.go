package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ImpulseHosting/terraform-provider-impulsewatch/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	tfprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestProviderSchemasAndRegistration(t *testing.T) {
	ctx := context.Background()
	p := New("1.1.0")()

	var pMeta tfprovider.MetadataResponse
	p.Metadata(ctx, tfprovider.MetadataRequest{}, &pMeta)
	if pMeta.TypeName != "impulsewatch" {
		t.Fatalf("expected provider type impulsewatch, got %q", pMeta.TypeName)
	}

	var pSchema tfprovider.SchemaResponse
	p.Schema(ctx, tfprovider.SchemaRequest{}, &pSchema)
	if pSchema.Diagnostics.HasError() {
		t.Fatalf("provider schema errors: %v", pSchema.Diagnostics)
	}

	resources := p.Resources(ctx)
	if len(resources) != 6 {
		t.Fatalf("expected 6 resources, got %d", len(resources))
	}
	for _, fn := range resources {
		r := fn()
		var sr resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &sr)
		if sr.Diagnostics.HasError() {
			t.Fatalf("resource schema error: %v", sr.Diagnostics)
		}
	}

	ds := p.DataSources(ctx)
	if len(ds) != 1 {
		t.Fatalf("expected 1 data source, got %d", len(ds))
	}
	var dsr datasource.SchemaResponse
	ds[0]().Schema(ctx, datasource.SchemaRequest{}, &dsr)
	if dsr.Diagnostics.HasError() {
		t.Fatalf("data source schema error: %v", dsr.Diagnostics)
	}
}

func TestClientCRUDAndProbeIPsRoundTrip(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/probe-ips.json" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"version":    "1.0",
				"updated_at": "2026-12-06T16:50:00Z",
				"ipv4_cidrs": []string{"144.202.71.188/32"},
				"ipv6_cidrs": []string{"2001:19f0:6400:28d0:5400:07ff:fe1f:5640/128"},
				"regions": []map[string]any{
					{"region": "us-central", "ipv4": "144.202.71.188", "ipv6": "2001:19f0:6400:28d0:5400:07ff:fe1f:5640", "active": true},
				},
			})
			return
		}
		if r.Header.Get("Authorization") != "Bearer iw_tf_test" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/monitors":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "mon-1", "name": "API", "type": "http", "target": "https://api.example.com/healthz",
				"interval_sec": 30, "timeout_ms": 5000, "regions": []string{"us-central", "us-east"}, "status": "up",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/monitors/mon-1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "mon-1", "name": "API", "type": "http", "target": "https://api.example.com/healthz",
				"interval_sec": 30, "timeout_ms": 5000, "regions": []string{"us-central", "us-east"}, "status": "up",
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/monitors/mon-1":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/alert-channels":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "ch-1", "name": "Ops", "type": "slack", "enabled": true})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/alert-channels":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"alert_channels": []map[string]any{{"id": "ch-1", "name": "Ops", "type": "slack", "enabled": true}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/status-pages":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sp-1", "slug": "acme", "title": "Acme Status", "is_public": true})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/maintenance-windows":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["name"] == nil || body["name"] == "" {
				http.Error(w, `{"error":"maintenance_window: name is required"}`, http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "mw-1", "name": body["name"]})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/groups":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "grp-1", "name": "Production Core", "color": "#2563eb", "monitor_ids": []string{"mon-1"}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/groups":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"groups": []map[string]any{{"id": "grp-1", "name": "Production Core", "color": "#2563eb", "monitor_ids": []string{"mon-1"}}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/vendor-radar/monitors":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "vr-1", "vendor_slug": "stripe", "early_warning_sensitivity": "high_confidence", "alert_channel_ids": []string{"ch-1"}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/vendor-radar/monitors":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"monitors": []map[string]any{{"id": "vr-1", "vendor_slug": "stripe", "early_warning_sensitivity": "high_confidence", "alert_channel_ids": []string{"ch-1"}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	cl := client.New("iw_tf_test", ts.URL, ts.URL+"/probe-ips.json", "1.1.0")
	ctx := context.Background()

	mon, err := cl.CreateMonitor(ctx, map[string]any{"name": "API", "type": "http", "target": "https://api.example.com/healthz"})
	if err != nil || mon.ID != "mon-1" {
		t.Fatalf("CreateMonitor failed: mon=%+v err=%v", mon, err)
	}
	if _, err := cl.GetMonitor(ctx, "mon-1"); err != nil {
		t.Fatalf("GetMonitor failed: %v", err)
	}
	if err := cl.DeleteMonitor(ctx, "mon-1"); err != nil {
		t.Fatalf("DeleteMonitor failed: %v", err)
	}
	ch, err := cl.CreateAlertChannel(ctx, map[string]any{"name": "Ops", "type": "slack", "config": map[string]any{}})
	if err != nil || ch.ID != "ch-1" {
		t.Fatalf("CreateAlertChannel failed: %v", err)
	}
	if _, err := cl.GetAlertChannel(ctx, "ch-1"); err != nil {
		t.Fatalf("GetAlertChannel failed: %v", err)
	}
	sp, err := cl.CreateStatusPage(ctx, map[string]any{"slug": "acme", "title": "Acme Status"})
	if err != nil || sp.ID != "sp-1" {
		t.Fatalf("CreateStatusPage failed: %v", err)
	}
	mw, err := cl.CreateMaintenanceWindow(ctx, map[string]any{"name": "DB Upgrade"})
	if err != nil || mw.ID != "mw-1" || mw.EffectiveName() != "DB Upgrade" {
		t.Fatalf("CreateMaintenanceWindow failed: mw=%+v err=%v", mw, err)
	}
	grp, err := cl.CreateGroup(ctx, map[string]any{"name": "Production Core"})
	if err != nil || grp.ID != "grp-1" {
		t.Fatalf("CreateGroup failed: grp=%+v err=%v", grp, err)
	}
	if _, err := cl.GetGroup(ctx, "grp-1"); err != nil {
		t.Fatalf("GetGroup failed: %v", err)
	}
	vr, err := cl.CreateVendorRadarMonitor(ctx, map[string]any{"vendor_slug": "stripe", "early_warning_sensitivity": "high_confidence"})
	if err != nil || vr.ID != "vr-1" || vr.EarlyWarningSensitivity != "high_confidence" {
		t.Fatalf("CreateVendorRadarMonitor failed: vr=%+v err=%v", vr, err)
	}
	if _, err := cl.GetVendorRadarMonitor(ctx, "vr-1"); err != nil {
		t.Fatalf("GetVendorRadarMonitor failed: %v", err)
	}
	ips, err := cl.FetchProbeIPs(ctx)
	if err != nil || len(ips.IPv4CIDRs) != 1 || ips.IPv4CIDRs[0] != "144.202.71.188/32" {
		t.Fatalf("FetchProbeIPs failed: ips=%+v err=%v", ips, err)
	}
}

func TestStateSyncPreservesAndUpdatesLists(t *testing.T) {
	ctx := context.Background()

	spModel := statusPageResourceModel{MonitorIDs: types.ListNull(types.StringType)}
	syncStatusPageState(ctx, &spModel, &client.StatusPage{ID: "sp-1", Slug: "acme", Title: "Acme", MonitorIDs: []string{"m1", "m2"}})
	if spModel.MonitorIDs.IsNull() || len(spModel.MonitorIDs.Elements()) != 2 {
		t.Fatalf("expected 2 monitor_ids synced on status page, got %v", spModel.MonitorIDs)
	}

	grpModel := groupResourceModel{
		MonitorIDs:       types.ListNull(types.StringType),
		VendorMonitorIDs: types.ListNull(types.StringType),
	}
	syncGroupState(ctx, &grpModel, &client.MonitorGroup{
		ID:               "grp-1",
		Name:             "Core",
		MonitorIDs:       []string{"m1"},
		VendorMonitorIDs: []string{"vr-1"},
	})
	if len(grpModel.MonitorIDs.Elements()) != 1 || len(grpModel.VendorMonitorIDs.Elements()) != 1 {
		t.Fatalf("expected group lists synced, got mon=%v vr=%v", grpModel.MonitorIDs, grpModel.VendorMonitorIDs)
	}

	vrModel := vendorRadarMonitorResourceModel{
		SelectedComponents: types.ListNull(types.StringType),
		AlertChannelIDs:    types.ListNull(types.StringType),
		StatusPageIDs:      types.ListNull(types.StringType),
	}
	syncVendorRadarState(ctx, &vrModel, &client.VendorRadarMonitor{
		ID:                      "vr-1",
		VendorSlug:              "stripe",
		EarlyWarningSensitivity: "high_confidence",
		SelectedComponents:      []string{"API"},
		AlertChannelIDs:         []string{"ch-1"},
		StatusPageIDs:           []string{"sp-1"},
	})
	if len(vrModel.SelectedComponents.Elements()) != 1 || len(vrModel.AlertChannelIDs.Elements()) != 1 || len(vrModel.StatusPageIDs.Elements()) != 1 {
		t.Fatalf("expected vendor radar lists synced")
	}

	monModel := monitorResourceModel{AlertChannelIDs: types.ListNull(types.StringType)}
	syncMonitorState(ctx, &monModel, &client.Monitor{ID: "m1", Name: "API", Type: "http", Target: "https://example.com", AlertChannelIDs: []string{"ch-1"}})
	if len(monModel.AlertChannelIDs.Elements()) != 1 {
		t.Fatalf("expected monitor alert_channel_ids synced")
	}
}
