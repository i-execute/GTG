#!/bin/sh
set -eu
[ "$#" -eq 1 ] || exit 2
kind=$1
case "$kind" in
    mtproto|botapi) title="Update $kind schema snapshot"; branch_prefix=schema-refresh ;;
    readme) title="Render README from verified snapshots"; branch_prefix=readme-refresh ;;
    *) exit 2 ;;
esac
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
cd "$root"
files=scripts/schema-snapshot-files.sh
git diff --cached --quiet HEAD -- || { printf '%s\n' 'refusing to include pre-staged changes' >&2; exit 1; }
[ "$(sh "$files" changed "$kind")" = changed=true ] || { printf '%s\n' 'snapshot unchanged'; exit 0; }
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
export GIT_INDEX_FILE="$tmp/index"
git read-tree HEAD
sh "$files" stage "$kind"
tree=$(git write-tree)
id=$(sh "$files" id "$kind" "$tree")
branch="$branch_prefix/$kind-$id"
ref="refs/heads/$branch"
prior=$(gh pr list --state all --base main --head "$branch" --limit 1 --json number --jq '.[0].number // empty')
if [ -n "$prior" ]; then
    printf 'snapshot already proposed: #%s\n' "$prior"
    exit 0
fi
if git ls-remote --exit-code origin "$ref" >/dev/null; then
    git fetch -q --no-tags --depth=1 origin "$ref"
    [ "$(git rev-parse 'FETCH_HEAD^{tree}')" = "$tree" ] || { printf '%s\n' 'existing branch has different contents; review manually' >&2; exit 1; }
else
    code=$?
    [ "$code" = 2 ] || exit "$code"
    commit=$(git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' -c commit.gpgsign=false commit-tree "$tree" -p HEAD -m "$title")
    git push origin "$commit:$ref"
fi
gh pr create --base main --head "$branch" --title "$title" --body "Validated against its tracked inputs. Review the source pin and generated changes before merging."
