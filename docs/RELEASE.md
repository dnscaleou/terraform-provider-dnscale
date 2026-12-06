# Release and Registry Publishing

This provider is published as `dnscaleou/dnscale` on the Terraform Registry.

References:

- HashiCorp provider publishing docs: https://developer.hashicorp.com/terraform/registry/providers/publishing
- HashiCorp provider documentation docs: https://developer.hashicorp.com/terraform/registry/providers/docs
- DNScale registry page: https://registry.terraform.io/providers/dnscaleou/dnscale

## Current Release Setup

- GitHub repository: `dnscaleou/terraform-provider-dnscale`
- Registry provider source: `dnscaleou/dnscale`
- Provider server address: `registry.terraform.io/dnscaleou/dnscale`
- Release automation: `.github/workflows/release.yml`
- Build/sign/upload config: `.goreleaser.yml`
- Registry manifest: `terraform-registry-manifest.json`
- Registry protocol: `6.0` because this provider uses Terraform Plugin Framework protocol 6.

The release workflow runs on tags matching `v*`. GoReleaser builds zip archives, includes the registry manifest, writes SHA256 checksums, signs the checksum file with GPG, and creates the GitHub release assets that the Terraform Registry ingests.

## One-Time Registry Requirements

These should already be configured for the existing `dnscaleou/dnscale` provider, but verify them before the next release if publishing fails:

- The GitHub repo must be public and named `terraform-provider-dnscale`.
- The Terraform Registry must have the signing public key registered under the `dnscaleou` namespace.
- GitHub repository secrets must exist:
  - `GPG_PRIVATE_KEY`: ASCII-armored private key exported with `gpg --armor --export-secret-keys <key-id-or-email>`.
  - `PASSPHRASE`: passphrase for the private key.
- The Registry webhook should be present on the GitHub repository. If releases stop appearing, use the provider settings page in the Registry to resync the webhook.

HashiCorp requires valid SemVer tags prefixed with `v`, for example `v1.0.1`. Do not replace, retag, or mutate an already published version; publish a new version instead.

## Publish v1.0.3

Run these commands from the provider repository (`providers/terraform-provider-dnscale` in the DNScale workspace). The annotated tag identifies the release commit. Pushing that tag starts the signed GitHub release. This release deploys the Terraform plugin and requires no API migration.

1. Check the release commit and local tag.

   ```bash
   git fetch origin main
   git log --oneline origin/main..v1.0.3
   git show --no-patch v1.0.3
   test "$(git rev-parse 'v1.0.3^{commit}')" = "$(git rev-parse main)"
   git diff --check origin/main..v1.0.3
   ```

2. Run the tests from the release commit. For acceptance, set `DNSCALE_API_URL` to a disposable API and `DNSCALE_API_KEY` to its test account credential. The account needs an active subscription, both DNS regions, and zone, record and DNSSEC read/write scopes.

   ```bash
   go test -race -count=1 ./...
   TF_ACC=1 DNSCALE_API_URL="${DNSCALE_API_URL:?set disposable API URL}" \
     DNSCALE_API_KEY="${DNSCALE_API_KEY:?set test account key}" \
     go test -count=1 -timeout 30m ./... -run TestAcc
   ```

3. Push the reviewed commits and verify the Tests workflow for that commit. To run live acceptance in GitHub Actions, configure the repository variable `DNSCALE_ACCEPTANCE_API_URL` and secret `DNSCALE_API_KEY` for the same disposable account.

   ```bash
   git push origin main
   gh run list --workflow test.yml --commit "$(git rev-parse 'v1.0.3^{commit}')"
   ```

4. Push the release tag after the checks pass. The Release workflow builds the platform archives, uploads the Registry manifest and signs the checksum list using the repository’s configured GPG key.

   ```bash
   git push origin refs/tags/v1.0.3
   gh run list --workflow release.yml --commit "$(git rev-parse 'v1.0.3^{commit}')"
   gh release view v1.0.3
   ```

5. Confirm Registry ingestion from a fresh workspace that uses direct Registry installation. Declare source `dnscaleou/dnscale` with version `= 1.0.3`, run `terraform init`, and verify that it installs the signed v1.0.3 package. For an existing workspace, follow the state checks in the [v1.0.3 upgrade guide](UPGRADE-1.0.3.md). [Registry release metadata](https://registry.terraform.io/v1/providers/dnscaleou/dnscale/1.0.3)

If publication fails, inspect the Release workflow and its assets before retrying. For a defect discovered after publication, keep the published tag immutable and prepare a new patch.

## Local Dry Run

Use this before pushing a tag if release config changes:

```bash
goreleaser check
goreleaser release --snapshot --clean
```

The snapshot command does not publish to GitHub or the Registry, but it validates that GoReleaser can build the expected archives locally.
