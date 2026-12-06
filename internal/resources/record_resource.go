package resources

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dnscale/terraform-provider-dnscale/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                   = &RecordResource{}
	_ resource.ResourceWithImportState    = &RecordResource{}
	_ resource.ResourceWithValidateConfig = &RecordResource{}
)

// NewRecordResource creates a new record resource
func NewRecordResource() resource.Resource {
	return &RecordResource{}
}

// RecordResource defines the resource implementation.
type RecordResource struct {
	client *client.Client
}

// RecordResourceModel describes the resource data model.
type RecordResourceModel struct {
	ID       types.String `tfsdk:"id"`
	ZoneID   types.String `tfsdk:"zone_id"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	Content  types.String `tfsdk:"content"`
	TTL      types.Int64  `tfsdk:"ttl"`
	Priority types.Int64  `tfsdk:"priority"`
	Disabled types.Bool   `tfsdk:"disabled"`
}

func (data RecordResourceModel) input(priority types.Int64) client.RecordInput {
	input := client.RecordInput{
		Name:     data.Name.ValueString(),
		Type:     data.Type.ValueString(),
		Content:  data.Content.ValueString(),
		TTL:      int(data.TTL.ValueInt64()),
		Disabled: data.Disabled.ValueBool(),
	}
	if !priority.IsNull() && !priority.IsUnknown() {
		value := int(priority.ValueInt64())
		input.Priority = &value
	}
	return input
}

func (data *RecordResourceModel) setRecord(record *client.Record) {
	content, priority := record.ContentAndPriority()
	// Preserve the HCL spelling when the API expanded a shorthand SRV or
	// unwrapped a quoted TXT. Imported records use the API representation.
	configured := data.Content.ValueString()
	if !data.Content.IsNull() && !data.Content.IsUnknown() {
		switch record.Type {
		case "TXT":
			if configured == record.Content || configured == `"`+record.Content+`"` {
				content = configured
			}
		case "MX", "SRV":
			if strings.TrimSuffix(configured, ".") == strings.TrimSuffix(content, ".") {
				content = configured
				break
			}
			fields := strings.Fields(content)
			if record.Type == "SRV" && len(fields) == 4 && fields[1] == "5" && fields[2] == "80" && strings.TrimSuffix(configured, ".") == strings.TrimSuffix(fields[3], ".") {
				content = configured
			}
		}
	}
	data.ID = types.StringValue(record.ID)
	data.Name = types.StringValue(record.Name)
	data.Type = types.StringValue(record.Type)
	data.Content = types.StringValue(content)
	data.TTL = types.Int64Value(int64(record.TTL))
	data.Disabled = types.BoolValue(record.Disabled)
	data.Priority = types.Int64Null()
	if priority != nil {
		data.Priority = types.Int64Value(int64(*priority))
	}
}

// An MX preference is part of its content-derived ID. An unchanged ID with a
// different preference can be a v1.0.2 binding to another value in the RRset.
func (data RecordResourceModel) checkMXBinding(record *client.Record) error {
	if data.Type.ValueString() == "MX" && !data.Priority.IsNull() && !data.Priority.IsUnknown() {
		_, priority := record.ContentAndPriority()
		if priority != nil && int64(*priority) != data.Priority.ValueInt64() {
			return fmt.Errorf("stored MX priority %d differs from priority %d at record ID %s. Back up state, verify both MX IDs in DNScale, and re-import the correct record before applying", data.Priority.ValueInt64(), *priority, record.ID)
		}
	}
	return nil
}

func (r *RecordResource) verifyMXBeforeWrite(ctx context.Context, data RecordResourceModel) error {
	if data.Type.ValueString() != "MX" || data.Priority.IsNull() {
		return nil
	}
	record, err := r.client.GetRecord(ctx, data.ZoneID.ValueString(), data.ID.ValueString())
	if err != nil {
		return err
	}
	return data.checkMXBinding(record)
}

func (r *RecordResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_record"
}

func (r *RecordResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DNS record in DNScale.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Record ID (base64 encoded).",
				Computed:    true,
			},
			"zone_id": schema.StringAttribute{
				Description: "Zone UUID that this record belongs to.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Full record name with trailing dot (e.g., www.example.com.).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Description: "DNS record type (A, AAAA, CNAME, MX, TXT, NS, SRV, CAA, PTR, ALIAS, TLSA, SSHFP, HTTPS, SVCB).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(
						"A", "AAAA", "CNAME", "MX", "TXT", "NS",
						"SRV", "CAA", "PTR", "ALIAS", "TLSA", "SSHFP",
						"HTTPS", "SVCB",
					),
				},
			},
			"content": schema.StringAttribute{
				Description: "Record value (IP address, hostname, text, etc.).",
				Required:    true,
			},
			"ttl": schema.Int64Attribute{
				Description: "Time-to-live in seconds. Must be between 300 and 86400. Default: 3600.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(3600),
				Validators: []validator.Int64{
					int64validator.AtLeast(300),
					int64validator.AtMost(86400),
				},
			},
			"priority": schema.Int64Attribute{
				Description: "Priority for MX and SRV records (0-65535). Omit to use the API preference.",
				Optional:    true,
				Computed:    true,
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
					int64validator.AtMost(65535),
				},
			},
			"disabled": schema.BoolAttribute{
				Description: "Whether the record is disabled. Default: false.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
		},
	}
}

func (r *RecordResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data RecordResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Priority.IsUnknown() || data.Priority.IsNull() || data.Type.IsUnknown() || data.Type.IsNull() {
		return
	}
	switch data.Type.ValueString() {
	case "MX":
		return
	case "SRV":
		fields := strings.Fields(data.Content.ValueString())
		if len(fields) == 4 {
			inline, err := strconv.ParseUint(fields[0], 10, 16)
			if err == nil && int64(inline) != data.Priority.ValueInt64() {
				resp.Diagnostics.AddAttributeError(path.Root("priority"), "Conflicting SRV priorities", "The priority attribute must match the first value in SRV content. You can omit the attribute when supplying full SRV content.")
			}
		}
	default:
		resp.Diagnostics.AddAttributeError(path.Root("priority"), "Invalid record priority", "Only MX and SRV records accept a separate priority. Omit the priority attribute for this record type.")
	}
}

func (r *RecordResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *RecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data RecordResourceModel

	var priority types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("priority"), &priority)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := data.input(priority)

	// Create record via API
	record, err := r.client.CreateRecord(ctx, data.ZoneID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create record, got error: %s", err))
		return
	}

	if record.ID == "" {
		resp.Diagnostics.AddError("Missing record ID", "The API accepted the write without returning a record ID. Inspect the zone and import the intended record before retrying.")
		return
	}
	data.setRecord(record)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data RecordResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get record from API
	record, err := r.client.GetRecord(ctx, data.ZoneID.ValueString(), data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read record, got error: %s", err))
		return
	}

	if err := data.checkMXBinding(record); err != nil {
		resp.Diagnostics.AddError("Ambiguous MX record in Terraform state", err.Error())
		return
	}
	data.setRecord(record)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data RecordResourceModel
	var state RecordResourceModel

	var priority types.Int64
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("priority"), &priority)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.verifyMXBeforeWrite(ctx, state); err != nil {
		resp.Diagnostics.AddError("Unable to verify MX record identity", err.Error())
		return
	}
	// An imported MX or abbreviated SRV may have a server-selected preference.
	// Keep it on unrelated edits. Full SRV RDATA already carries its own value.
	if priority.IsNull() && (data.Type.ValueString() == "MX" ||
		(data.Type.ValueString() == "SRV" && len(strings.Fields(data.Content.ValueString())) == 1)) {
		priority = state.Priority
	}
	input := data.input(priority)

	// Update record via API (uses the state's ID)
	record, err := r.client.UpdateRecord(ctx, data.ZoneID.ValueString(), state.ID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update record, got error: %s", err))
		return
	}

	if record.ID == "" {
		resp.Diagnostics.AddError("Missing record ID", "The API accepted the write without returning a record ID. Inspect the zone and import the intended record before retrying.")
		return
	}
	data.setRecord(record)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *RecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data RecordResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delete record via API
	err := r.verifyMXBeforeWrite(ctx, data)
	if err == nil {
		err = r.client.DeleteRecord(ctx, data.ZoneID.ValueString(), data.ID.ValueString())
	}
	if err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete record, got error: %s", err))
		return
	}
}

func (r *RecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import format: zone_id/record_id
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID must be in format: zone_id/record_id",
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("zone_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
