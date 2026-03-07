#!/usr/bin/env bash
set -e

echo "Release vstate"
echo "--------------"
echo ""
echo "Bump type:"
echo "  1) patch  (1.2.3 -> 1.2.4)"
echo "  2) minor  (1.2.3 -> 1.3.0)"
echo "  3) major  (1.2.3 -> 2.0.0)"
echo ""
read -r -p "Choose [1/2/3]: " choice

case "$choice" in
  1|patch) bump="patch" ;;
  2|minor) bump="minor" ;;
  3|major) bump="major" ;;
  *)       echo "error: invalid choice"; exit 1 ;;
esac

latest_tag="$(git tag --list 'v*' --sort=-v:refname | head -1)"

if [ -z "$latest_tag" ]; then
  major=0; minor=0; patch=0
else
  ver="${latest_tag#v}"
  major="$(echo "$ver" | cut -d. -f1)"
  minor="$(echo "$ver" | cut -d. -f2)"
  patch="$(echo "$ver" | cut -d. -f3)"
fi

case "$bump" in
  major) major=$((major + 1)); minor=0; patch=0 ;;
  minor) minor=$((minor + 1)); patch=0 ;;
  patch) patch=$((patch + 1)) ;;
esac

version="${major}.${minor}.${patch}"
tag="v${version}"

echo ""
echo "Current: ${latest_tag:-none}"
echo "Next:    ${tag}"
echo ""

if git rev-parse "$tag" &>/dev/null; then
  echo "error: tag $tag already exists"
  exit 1
fi

read -r -p "Create and push tag ${tag}? [y/N] " confirm
if [[ ! "$confirm" =~ ^[yY] ]]; then
  echo "Aborted."
  exit 0
fi

git tag "$tag"
git push origin "$tag"
echo "Done. Tag $tag pushed. Check Actions for the release build."
