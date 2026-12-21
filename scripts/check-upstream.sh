#!/bin/sh
# Preview a subtree merge of a fetched tag or upstream branch without changing HEAD.
set -eu
cd "$(dirname "$0")/.."
if [ "$#" -gt 1 ]; then
  echo "Usage: sh scripts/check-upstream.sh [vX.Y.Z|upstream/main]" >&2
  exit 2
fi
target=${1:-upstream/main}
revision=$(git rev-parse --verify --end-of-options "$target^{commit}")
base=$(git merge-base HEAD "$revision") || {
  echo "未找到共同历史，请确认目标属于 Sub2API upstream。" >&2
  exit 2
}
if [ -n "$(git status --porcelain -- sub2api)" ]; then
  echo '预览仅包含已提交内容，请先保存并提交 sub2api/ 下的改动。' >&2
  exit 2
fi
git log -1 --format='当前共同基线 %h %s' "$base"
git log -1 --format='上游目标 %h %s' "$revision"
if git merge-base --is-ancestor "$revision" HEAD; then
  echo '目标已包含在当前分支中。'
  exit 0
fi
echo '上游数据库迁移文件变化'
git diff --name-status "$base" "$revision" -- backend/migrations/
if result=$(git merge-tree --write-tree --name-only -Xsubtree=sub2api HEAD "$revision"); then
  tree=$(printf '%s\n' "$result" | head -n 1)
  if ! git diff --quiet HEAD "$tree" -- . ':(exclude)sub2api'; then
    echo '合并会修改 sub2api/ 以外的文件，请检查目标版本。' >&2
    exit 2
  fi
  git diff --shortstat HEAD "$tree" -- sub2api/
  python3 scripts/check-overrides.py --ref "$revision"
  echo '预览未发现合并冲突。未修改工作区，仍需构建和测试。'
else
  rc=$?
  printf '%s\n' "$result" >&2
  exit "$rc"
fi
