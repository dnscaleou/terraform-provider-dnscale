package resources

import (
	"context"
	"testing"

	"github.com/dnscale/terraform-provider-dnscale/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestNormalizeRecordContent tests the normalizeRecordContent function
func TestNormalizeRecordContent(t *testing.T) {
	tests := []struct {
		name       string
		recordType string
		content    string
		priority   *int
		want       string
	}{
		// TXT record tests
		{
			name:       "TXT with double quotes",
			recordType: "TXT",
			content:    "\"v=spf1 -all\"",
			priority:   nil,
			want:       "v=spf1 -all",
		},
		{
			name:       "TXT with single quotes",
			recordType: "TXT",
			content:    "'v=spf1 -all'",
			priority:   nil,
			want:       "v=spf1 -all",
		},
		{
			name:       "TXT without quotes",
			recordType: "TXT",
			content:    "v=spf1 -all",
			priority:   nil,
			want:       "v=spf1 -all",
		},
		{
			name:       "TXT empty string",
			recordType: "TXT",
			content:    "",
			priority:   nil,
			want:       "",
		},
		{
			name:       "TXT single char",
			recordType: "TXT",
			content:    "a",
			priority:   nil,
			want:       "a",
		},
		{
			name:       "TXT only quotes",
			recordType: "TXT",
			content:    "\"\"",
			priority:   nil,
			want:       "",
		},
		{
			name:       "TXT DKIM key with quotes",
			recordType: "TXT",
			content:    "\"v=DKIM1; k=rsa; p=MIGfMA0...\"",
			priority:   nil,
			want:       "v=DKIM1; k=rsa; p=MIGfMA0...",
		},

		// MX record tests
		{
			name:       "MX with priority prefix",
			recordType: "MX",
			content:    "10 mail.example.com.",
			priority:   intPtr(10),
			want:       "mail.example.com.",
		},
		{
			name:       "MX with zero priority",
			recordType: "MX",
			content:    "0 mail.example.com.",
			priority:   intPtr(0),
			want:       "mail.example.com.",
		},
		{
			name:       "MX with high priority",
			recordType: "MX",
			content:    "99 backup-mx.example.com.",
			priority:   intPtr(99),
			want:       "backup-mx.example.com.",
		},
		{
			name:       "MX without priority prefix",
			recordType: "MX",
			content:    "mail.example.com.",
			priority:   nil,
			want:       "mail.example.com.",
		},
		{
			name:       "MX with non-numeric prefix",
			recordType: "MX",
			content:    "abc mail.example.com.",
			priority:   nil,
			want:       "abc mail.example.com.",
		},
		{
			name:       "MX empty content",
			recordType: "MX",
			content:    "",
			priority:   nil,
			want:       "",
		},

		// A record tests (should not be modified)
		{
			name:       "A record",
			recordType: "A",
			content:    "192.0.2.1",
			priority:   nil,
			want:       "192.0.2.1",
		},

		// AAAA record tests (should not be modified)
		{
			name:       "AAAA record",
			recordType: "AAAA",
			content:    "2001:db8::1",
			priority:   nil,
			want:       "2001:db8::1",
		},

		// CNAME record tests (should not be modified)
		{
			name:       "CNAME record",
			recordType: "CNAME",
			content:    "example.com.",
			priority:   nil,
			want:       "example.com.",
		},

		// SRV record tests (should not be modified - weight/port/target are part of content)
		{
			name:       "SRV record",
			recordType: "SRV",
			content:    "10 20 443 server.example.com.",
			priority:   intPtr(10),
			want:       "10 20 443 server.example.com.",
		},

		// NS record tests (should not be modified)
		{
			name:       "NS record",
			recordType: "NS",
			content:    "ns1.example.com.",
			priority:   nil,
			want:       "ns1.example.com.",
		},

		// CAA record tests (should not be modified)
		{
			name:       "CAA record",
			recordType: "CAA",
			content:    "0 issue \"letsencrypt.org\"",
			priority:   nil,
			want:       "0 issue \"letsencrypt.org\"",
		},

		// PTR record tests (should not be modified)
		{
			name:       "PTR record",
			recordType: "PTR",
			content:    "host.example.com.",
			priority:   nil,
			want:       "host.example.com.",
		},

		// ALIAS record tests (should not be modified)
		{
			name:       "ALIAS record",
			recordType: "ALIAS",
			content:    "example.com.",
			priority:   nil,
			want:       "example.com.",
		},

		// SVCB record tests (should not be modified)
		{
			name:       "SVCB record",
			recordType: "SVCB",
			content:    "1 api.example.com.",
			priority:   nil,
			want:       "1 api.example.com.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := (client.Record{Type: tt.recordType, Content: tt.content, Priority: tt.priority}).ContentAndPriority()
			if got != tt.want {
				t.Errorf("normalizeRecordContent(%q, %q) = %q, want %q",
					tt.recordType, tt.content, got, tt.want)
			}
		})
	}
}

// intPtr is a helper to create *int values for tests
func intPtr(i int) *int {
	return &i
}

// TestNormalizeRecordContent_EdgeCases tests edge cases for record normalization
func TestNormalizeRecordContent_EdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		recordType string
		content    string
		want       string
	}{
		{
			name:       "TXT with nested quotes",
			recordType: "TXT",
			content:    "\"hello \"world\"\"",
			want:       "hello \"world\"",
		},
		{
			name:       "MX with multiple spaces",
			recordType: "MX",
			content:    "10  mail.example.com.",
			want:       " mail.example.com.",
		},
		{
			name:       "TXT with only opening quote",
			recordType: "TXT",
			content:    "\"hello",
			want:       "\"hello",
		},
		{
			name:       "TXT with mismatched quotes",
			recordType: "TXT",
			content:    "\"hello'",
			want:       "\"hello'",
		},
		{
			name:       "MX with space only",
			recordType: "MX",
			content:    " ",
			want:       " ",
		},
		{
			name:       "Unknown record type",
			recordType: "UNKNOWN",
			content:    "some value",
			want:       "some value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := (client.Record{Type: tt.recordType, Content: tt.content}).ContentAndPriority()
			if got != tt.want {
				t.Errorf("normalizeRecordContent(%q, %q) = %q, want %q",
					tt.recordType, tt.content, got, tt.want)
			}
		})
	}
}

func TestRecordPresentationAndBinding(t *testing.T) {
	for _, tc := range []struct {
		kind, configured, remote, want string
		priority                       int64
	}{
		{"TXT", `"hello"`, "hello", `"hello"`, -1},
		{"TXT", "'literal'", "'literal'", "'literal'", -1},
		{"MX", "mx.example.", "0 mx.example.", "mx.example.", 0},
		{"MX", "mx.example", "0 mx.example.", "mx.example", 0},
		{"SRV", "10 5 80 target.example", "10 5 80 target.example.", "10 5 80 target.example", 10},
		{"SRV", "host.example", "10 5 80 host.example.", "host.example", 10},
		{"SRV", "10 2 443 host.example.", "10 2 443 host.example.", "10 2 443 host.example.", 10},
		{"SRV", "host.example.", "10 2 443 host.example.", "10 2 443 host.example.", 10},
	} {
		data := RecordResourceModel{Content: types.StringValue(tc.configured)}
		data.setRecord(&client.Record{Type: tc.kind, Content: tc.remote, ID: "test-id"})
		if data.Content.ValueString() != tc.want || (tc.priority == -1) != data.Priority.IsNull() || tc.priority >= 0 && data.Priority.ValueInt64() != tc.priority {
			t.Errorf("%s %q: content=%v priority=%v", tc.kind, tc.configured, data.Content, data.Priority)
		}
	}
	stored := RecordResourceModel{Type: types.StringValue("MX"), Priority: types.Int64Value(20)}
	if err := stored.checkMXBinding(&client.Record{Type: "MX", Content: "10 mail.example.", ID: "sibling"}); err == nil {
		t.Fatal("accepted a v1.0.2 binding to the wrong sibling")
	}
}

func TestRecordPriorityValidation(t *testing.T) {
	ctx := context.Background()
	r := NewRecordResource().(*RecordResource)
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, tc := range []struct {
		name          string
		kind, content types.String
		priority      types.Int64
		wantError     bool
	}{
		{"TXT zero", types.StringValue("TXT"), types.StringValue("text"), types.Int64Value(0), true},
		{"TXT omitted", types.StringValue("TXT"), types.StringValue("text"), types.Int64Null(), false},
		{"unknown type", types.StringUnknown(), types.StringValue("text"), types.Int64Value(0), false},
		{"unknown priority", types.StringValue("TXT"), types.StringValue("text"), types.Int64Unknown(), false},
		{"MX zero", types.StringValue("MX"), types.StringValue("mx.example."), types.Int64Value(0), false},
		{"SRV conflicting", types.StringValue("SRV"), types.StringValue("10 5 80 target.example."), types.Int64Value(0), true},
		{"SRV matching", types.StringValue("SRV"), types.StringValue("0 5 80 target.example."), types.Int64Value(0), false},
		{"SRV unresolved content", types.StringValue("SRV"), types.StringUnknown(), types.Int64Value(0), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			data := RecordResourceModel{Type: tc.kind, Content: tc.content, Priority: tc.priority}
			if diags := plan.Set(ctx, &data); diags.HasError() {
				t.Fatal(diags)
			}
			var response resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}}, &response)
			if response.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("diagnostics: %v", response.Diagnostics)
			}
		})
	}
}
