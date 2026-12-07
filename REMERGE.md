# Remerge Builds of the Leaseweb Provider

This repository is remerge's fork of
[LeaseWeb/terraform-provider-leaseweb](https://github.com/LeaseWeb/terraform-provider-leaseweb).
It builds the provider that remerge workspaces use while they need a fix
upstream has not released yet, and it is where remerge's fixes are prepared
for upstream. Workspaces use upstream's `LeaseWeb/leaseweb` by default and
switch to `app.terraform.io/remerge/leaseweb` only while they need such a fix.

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

- `.github/workflows/release.yml`: keep our trigger, environment and publish
  step, and take upstream's action version bumps.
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

Tag `main` with `vX.Y.Z-remerge.N`, where `X.Y.Z` is the last upstream
release merged into `main` and `N` counts our releases on top of it:

```sh
git tag v1.32.1-remerge.1 origin/main
git push origin v1.32.1-remerge.1
```

The tag starts the `Release` workflow in the `release` environment, which a
member of `core` approves in the Actions tab. GoReleaser builds linux and
darwin for amd64 and arm64 and signs the checksums with the remerge provider
signing key (`BE4A06EBF9E0332A`). The workflow then publishes the version to
the HCP Terraform private registry.

Versions with a `-remerge.N` suffix are prereleases, and version constraints
such as `~>` never match them. Pin the exact version:

```hcl
terraform {
  required_providers {
    leaseweb = {
      source  = "app.terraform.io/remerge/leaseweb"
      version = "1.32.1-remerge.1"
    }
  }
}
```

Moving a workspace between `LeaseWeb/leaseweb` and `remerge/leaseweb` in either
direction also needs `terraform state replace-provider` in that workspace.

The registry entries, the signing key and the `release` environment are
managed in remerge/terraform-cloud (`registry-providers.tf`).
