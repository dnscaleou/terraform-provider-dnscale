# Upgrading from v1.0.2 to v1.0.3

This patch updates DNSSEC flags in place and tracks MX values by their exact record IDs. Existing resource addresses and import formats remain compatible. The main upgrade check is for MX state that v1.0.2 may already have bound to a sibling.

## Check existing state

In each affected workspace, back up state securely and inspect duplicate MX bindings before changing the version. Run this with the currently installed provider. Terraform state can contain secrets.

```bash
umask 077
terraform state pull > before-dnscale-v1.0.3.tfstate
terraform show -json | jq -r '
  def modules: ., (.child_modules[]? | modules);
  [.values.root_module | modules | .resources[]?
   | select(.mode == "managed" and .type == "dnscale_record" and .values.type == "MX")]
  | group_by([.values.zone_id, .values.id])[]
  | select(length > 1) | map(.address) | join("  ")'
```

Review each reported group. Also check MX values with the same owner and exchange but different preferences, including ones whose sibling is managed outside Terraform. Compare each address’s configured priority with the **full MX content and ID** returned by the DNScale records API. The provider can detect a stored priority that conflicts with its ID. An earlier refresh may already have overwritten that priority. The configured preference and the API inventory then establish which binding belongs to each address.

## Upgrade and plan

1. Set the required provider source to `dnscaleou/dnscale` and the version to `= 1.0.3`. Run `terraform init -upgrade` and review the change to `.terraform.lock.hcl`.
2. Run `terraform plan`. If Terraform reports an ambiguous MX binding or proposes an unexpected MX edit or signing-key replacement, resolve its identity before applying.
3. For each incorrectly bound address, confirm its intended zone UUID and exact record ID from `GET /v1/zones/{zone_id}/records`. Follow pagination for large zones. Back up state, coordinate with other workspace writers, and rebind just that address. The following example changes only Terraform’s tracking of an existing record.

   ```bash
   terraform state rm -dry-run 'dnscale_record.secondary_mail'
   terraform state rm 'dnscale_record.secondary_mail'
   terraform import 'dnscale_record.secondary_mail' 'ZONE_UUID/VERIFIED_RECORD_ID'
   terraform plan
   ```

4. Verify that every MX address maps to its own intended value. A flag-only DNSSEC plan should show an in-place change. An explicit algorithm, role or key-size change can replace the signer. Review the saved plan before applying and commit the reviewed dependency lock file.

For SRV records, write the full `priority weight port target.` value. Omit the separate priority or set it to the same preference. Remove a separate priority from other record types except MX.
