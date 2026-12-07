#!/usr/bin/env bash
# Publish the GoReleaser output in dist/ as a version of the private provider
# remerge/leaseweb in the HCP Terraform private registry:
# https://developer.hashicorp.com/terraform/cloud-docs/registry/publish-providers
#
# The registry does not pull anything from GitHub. This script creates the
# version, uploads the SHA256SUMS file and its signature, then creates one
# platform per zip archive and uploads the archive.
#
# Environment:
#   TFE_TOKEN  team token with Manage Private Registry (provider-publisher)
#   KEY_ID     ID of the GPG key that signed SHA256SUMS, as registered
#   VERSION    tag that is released, with or without the leading "v"
set -euo pipefail

: "${TFE_TOKEN:?}" "${KEY_ID:?}" "${VERSION:?}"

organization=remerge
name=leaseweb
project=terraform-provider-${name}
version=${VERSION#v}
dist=dist
api=https://app.terraform.io/api/v2/organizations/${organization}
api=${api}/registry-providers/private/${organization}/${name}
shasums=${dist}/${project}_${version}_SHA256SUMS

# api METHOD URL BODY: call the registry API and print the response body.
api() {
  curl --silent --show-error --fail-with-body --retry 3 \
    --request "$1" \
    --header "Authorization: Bearer ${TFE_TOKEN}" \
    --header "Content-Type: application/vnd.api+json" \
    --data "$3" \
    "$2"
}

# upload FILE URL: upload a file to a one-time upload URL from the API.
upload() {
  curl --silent --show-error --fail-with-body --retry 3 \
    --upload-file "$1" "$2"
}

protocols=$(jq --compact-output '.metadata.protocol_versions' \
  terraform-registry-manifest.json)

echo "Creating version ${version} (key ${KEY_ID}, protocols ${protocols})"
body=$(
  jq --null-input --compact-output \
    --arg version "$version" \
    --arg key "$KEY_ID" \
    --argjson protocols "$protocols" \
    '{data: {
      type: "registry-provider-versions",
      attributes: {version: $version, "key-id": $key, protocols: $protocols}
    }}'
)
response=$(api POST "${api}/versions" "$body")
upload "$shasums" \
  "$(jq --raw-output '.data.links["shasums-upload"]' <<<"$response")"
upload "${shasums}.sig" \
  "$(jq --raw-output '.data.links["shasums-sig-upload"]' <<<"$response")"

for archive in "${dist}/${project}_${version}_"*.zip; do
  filename=$(basename "$archive")
  platform=${filename#"${project}_${version}_"}
  platform=${platform%.zip}
  os=${platform%_*}
  arch=${platform#*_}
  shasum=$(awk -v file="$filename" '$2 == file { print $1 }' "$shasums")
  if [[ -z $shasum ]]; then
    echo "${filename} is missing from ${shasums}" >&2
    exit 1
  fi

  echo "Uploading ${os}/${arch}"
  body=$(
    jq --null-input --compact-output \
      --arg os "$os" \
      --arg arch "$arch" \
      --arg shasum "$shasum" \
      --arg filename "$filename" \
      '{data: {
        type: "registry-provider-version-platforms",
        attributes: {os: $os, arch: $arch, shasum: $shasum, filename: $filename}
      }}'
  )
  response=$(api POST "${api}/versions/${version}/platforms" "$body")
  upload "$archive" \
    "$(jq --raw-output '.data.links["provider-binary-upload"]' <<<"$response")"
done

echo "Published ${organization}/${name} ${version}"
