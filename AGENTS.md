# AGENTS.md

Read `CLAUDE.md` for the project rules. In `zkevindev/alma`, the following
workflow takes precedence over its upstream release instructions.

## Fork 工作流

- `upstream` 指向官方仓库 `yetone/alma`，只拉取更新。推送目标为自己的 `origin`（`zkevindev/alma`）。
- `main` 只快进到 `upstream/main`。定制改动提交到 `dev`，或从 `dev` 创建功能分支再合回 `dev`。不要把 `dev` 合回 `main`。
- 日常开发和同步不触发发版。只有用户明确要求发版时才升版本、打标签或发布。

### 同步 Alma 最新代码

先用 `git status --short --branch` 和 `git remote -v` 核对工作区和远端。有未提交改动时先保留现场，避免覆盖。以下命令逐步执行，任何一步失败都先停下处理。

```sh
(
    set -e
    test -z "$(git status --porcelain)" || { echo "请先处理工作区改动" >&2; exit 1; }
    git fetch origin
    git fetch upstream main
    for ref in main origin/main; do
        git merge-base --is-ancestor "$ref" upstream/main || {
            echo "请检查 $ref 与 upstream/main 的差异" >&2
            exit 1
        }
    done
    git switch main
    git merge --ff-only upstream/main
    git switch dev
    if git show-ref --verify --quiet refs/remotes/origin/dev; then
        git merge --ff-only origin/dev
    fi
    git merge main
)
```

若任一 `main` 含有上游没有的提交，或本地与远端 `dev` 已分叉，先检查差异，禁止强推或硬重置。
合并 `main` 到 `dev` 时逐项解决冲突，保留定制功能和上游修复。遇到无法判断的行为差异，先向用户确认。

按 `CLAUDE.md` 的 Development Commands 运行受影响模块的测试，并回归相关定制功能。
用 `git merge-base --is-ancestor upstream/main dev` 确认已包含上游更新，最后留在 `dev`。
如需同步到 GitHub，验证通过后执行 `git push origin main` 和 `git push -u origin dev`。

## Every UI is MyGo (`desktop-native/`); the React/Electron UI is gone

- The Alma desktop app users run (0.4.491 and later) is the native app in
  `desktop-native/` (Go + MyGo). Every desktop UI change goes there.
- The browser Web UI of `alma-server` is the same native app built for
  browsers (`desktop-native/main_js.go`, GOOS=js GOARCH=wasm): `pnpm
  build:web` builds it into `desktop-native/build/web`, and every package
  stages it as `resources/web` (`cmd/almapack/web.go`).
- The React renderer (`src/`, `web/`, `connected.html`) is removed. Don't
  add a web/React UI back: a new UI surface is MyGo. Contracts the backend
  and the clients share live in `shared/`.
- `electron/` is the backend (`alma-server`). Its Electron shell
  (`main.ts`, `preload.ts`, windows, IPC) is retired: don't fix or extend it.

## Translations

Before you add or change a string the user sees, read
[docs/translating.md](docs/translating.md): where the strings of each app
live, what checks them, and the Korean glossary.

## Credit who reported it

A fix or feature that came from someone's report names them, so the
contributors wall (alma.now/docs/contributors) credits them on the next
regeneration (`node scripts/contributors/cli.mjs`):

- Put `(Discord: name)`, `(X: @handle)` or `(GitHub: alma-releases#N)` at the
  end of the subject, or a body line `Reported by <name> on <platform>.`
  Several reporters: `(Discord: Kano, tangcuyu)`.
- A patch someone sent: `Co-authored-by: Name <their public GitHub noreply address>`.
- Names only, as they appear publicly. Never an email of a reporter.
- A credit left out of an old commit goes in
  `scripts/contributors/contributors-credits.txt` as `<sha> <name> on <platform>`.
