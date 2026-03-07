#!/usr/bin/env bash
# Prompts for a version, creates tag v<version> and pushes. GitHub Action then builds and publishes the release.
set -e

echo "Release vstate"
echo "--------------"
read -r -p "Version to release (e.g. 1.0.0): " raw
version="${raw#v}"
tag="v${version}"

if [[ -z "$version" ]]; then
  echo "error: version is required"
  exit 1
fi

if git rev-parse "$tag" &>/dev/null; then
  echo "error: tag $tag already exists"
  exit 1
fi

echo ""
echo "Will create tag: $tag"
echo "Then push to origin (this will trigger the release workflow)."
read -r -p "Continue? [y/N] " confirm
if [[ ! "$confirm" =~ ^[yY] ]]; then
  echo "Aborted."
  exit 0
fi

git tag "$tag"
git push origin "$tag"
echo "Done. Tag $tag pushed. Check Actions for the release build."
