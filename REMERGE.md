# Remerge Builds of the Leaseweb Provider

This repository is remerge's fork of
[LeaseWeb/terraform-provider-leaseweb](https://github.com/LeaseWeb/terraform-provider-leaseweb).
It builds the provider that remerge workspaces use while they need a fix
upstream has not released yet, and it is where remerge's fixes are prepared
for upstream. Workspaces use upstream's `LeaseWeb/leaseweb` by default and
switch to `remerge/leaseweb` only while they need such a fix.

## Branches

`main` is remerge's provider: upstream's code, our patches that upstream has
not released yet, and this release setup. Every change reaches `main` through
a pull request merged with a merge commit.

## Syncing Upstream

Bring in an upstream release through a pull request:

```sh
git remote add upstream https://github.com/LeaseWeb/terraform-provider-leaseweb.git
git fetch upstream --tags
git switch -c CORE-1234-sync-v1.33.0 origin/main
git merge v1.33.0
```

Expected conflicts:

- `.github/workflows/release.yml`: keep our tag pattern and `release`
  environment, take everything else from upstream.
- `.goreleaser.yml`: keep our reduced platform list.
- Files of a patch that upstream merged in its own form: take upstream's
  version.

## Contributing Upstream

Keep each fix in its own commit with a
[conventional commit](https://www.conventionalcommits.org/) message, separate
from release setup changes. To send it upstream, cherry-pick it onto a branch
cut from upstream's `main` and open a pull request against
LeaseWeb/terraform-provider-leaseweb:

```sh
git fetch upstream
git switch -c CORE-1234-fix-something upstream/main
git cherry-pick <commit>
git push origin CORE-1234-fix-something
```

## Releasing

Tag `main` with `vX.Y.P`, where `X.Y.Z` is the last upstream release merged
into `main`, `N` counts our releases on top of it, and `P = Z × 1000 + N`. On
upstream 1.32.1 our second release is `v1.32.1002`; after merging upstream
1.32.2 the next one is `v1.32.2001`:

```sh
git tag v1.32.1002 origin/main
git push origin v1.32.1002
```

Upstream never reaches patch numbers this high, so our tags stay apart from
the upstream tags the fork carries. Versions still increase with every
release, and they are regular releases rather than prereleases, so modules can
leave the version out and version constraints such as `>=` match them.

The tag starts the `Release` workflow in the `release` environment, which a
member of `core` approves in the Actions tab. GoReleaser builds linux and
darwin for amd64 and arm64 and signs the checksums with the remerge provider
signing key (`BE4A06EBF9E0332A`) and publishes them as a GitHub release. The
public Terraform Registry picks the release up as a version of
[`remerge/leaseweb`](https://registry.terraform.io/providers/remerge/leaseweb)
and verifies the signature with the public key registered for the `remerge`
namespace.

Workspaces pin the exact version:

```hcl
terraform {
  required_providers {
    leaseweb = {
      source  = "remerge/leaseweb"
      version = "1.32.1004"
    }
  }
}
```

Earlier tags (`v1.32.1-remerge.N`) used a prerelease suffix, which only an
exact pin selects.

Moving a workspace between `LeaseWeb/leaseweb` and `remerge/leaseweb` in either
direction also needs `terraform state replace-provider` in that workspace. So
does the move from the retired `app.terraform.io/remerge/leaseweb`, which
served releases up to `v1.32.1003` from the HCP Terraform private registry.

The `release` environment and its signing-key secrets are still managed in
remerge/terraform-cloud (`registry-providers.tf`).
