package resources

import (
	"context"
	"encoding/json"
	"github.com/dnscale/terraform-provider-dnscale/internal/client"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDNSSECKeyTypeStateValue(t *testing.T) {
	tests := []struct {
		name       string
		configured types.String
		apiKeyType string
		want       string
	}{
		{
			name:       "preserves configured KSK when API returns CSK",
			configured: types.StringValue("KSK"),
			apiKeyType: "csk",
			want:       "KSK",
		},
		{
			name:       "preserves configured lowercase CSK",
			configured: types.StringValue("csk"),
			apiKeyType: "csk",
			want:       "csk",
		},
		{
			name:       "uses API value for import",
			configured: types.StringNull(),
			apiKeyType: "csk",
			want:       "CSK",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dnssecKeyTypeStateValue(tt.configured, tt.apiKeyType)
			if got.ValueString() != tt.want {
				t.Fatalf("dnssecKeyTypeStateValue() = %q, want %q", got.ValueString(), tt.want)
			}
		})
	}
}

func TestResolveKeyAcrossRegions(t *testing.T) {
	const public = "257 3 13 cHVibGlj"
	state := DNSSECKeyResourceModel{ZoneID: types.StringValue("zone"), ID: types.Int64Value(17), DNSKey: types.StringValue(public)}
	for _, tc := range []struct {
		name    string
		keys    []client.Cryptokey
		want    int
		wantErr bool
	}{
		{"moved and old ID reused", []client.Cryptokey{{ID: 17, DNSKey: "257 3 13 b3RoZXI="}, {ID: 23, DNSKey: public}}, 23, false},
		{"reused ID alone", []client.Cryptokey{{ID: 17, DNSKey: "257 3 13 b3RoZXI="}}, 0, true},
		{"ambiguous identity", []client.Cryptokey{{ID: 17, DNSKey: public}, {ID: 23, DNSKey: public}}, 0, true},
		{"missing key", nil, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v1/zones/zone/dnssec/cryptokeys" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				var response client.CryptokeysAPIResponse
				response.Data.Cryptokeys = tc.keys
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			resource := DNSSECKeyResource{client: client.NewClient("test", server.URL)}
			key, err := resource.resolveKey(context.Background(), state)
			if (err != nil) != tc.wantErr || (key == nil) != (tc.want == 0) || key != nil && key.ID != tc.want {
				t.Fatalf("resolveKey returned %v, %v", key, err)
			}
		})
	}
}
