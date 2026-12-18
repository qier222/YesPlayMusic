# AGENTS.md

English | [简体中文](AGENTS.zh-CN.md)

- The app is the Go version in `mygo/` (built with [MyGo](https://github.com/egoist/mygo)); the Flutter app was removed in 3.2. See [mygo/README.md](mygo/README.md).
- Verify (in `mygo/`): `go vet ./...` and `go test -race ./...` must pass, and every platform must compile (`CGO_ENABLED=0 GOOS=darwin|linux|windows GOARCH=amd64|arm64 go build .`). Run `gofmt -w` on the Go files you touch. Start test instances with `YPM_MUTE=1`.
- Build: Go 1.27.3 or later (`mygo/go.mod`); `go run .` in `mygo/` for development, `mygo/scripts/package.sh macos-arm64|macos-x64|windows-x64|windows-arm64|linux-x64|linux-arm64` for a package. libmpv is loaded at run time: Homebrew `mpv` on macOS, `libmpv2` on Linux, `libmpv-2.dll` beside the exe on Windows.
- The version lives only in `appVersion` in `mygo/system.go`; `mygo/scripts/package.sh` reads it from there (`TestThePackagesTakeTheAppsVersion` checks it).
- The app has no built-in online source: everything online comes from plugins ([plugin guide](docs/plugins.md)). New source ops go in `mygo/internal/plugin/source.go` (`Op` constants and `Source`), models in `mygo/internal/model`, cached requests in `mygo/internal/app/online`, and the docs.
- Release process and required secrets: [release guide](docs/releasing.md).
- Keep history linear: no merge commits. Update a branch with `git rebase main`, never `git merge main`; land it on `main` with `git merge --ff-only <branch>` (rebase first if that fails). Pull with `git pull --rebase`.
- Write commit messages and code comments in English.
- Commit messages follow Conventional Commits: `type(scope): summary`, e.g. `fix(plugin): handle timeout when source is offline`. Types: `feat` `fix` `docs` `refactor` `perf` `test` `chore` `build` `ci`. The scope is optional; prefer a module name (`player`, `plugin`, `music`, `cache`, `net`, `ui`, `l10n`, `mcp`, `landing`). Write the summary in the imperative mood, at most 72 characters, with no trailing period. Add a body after a blank line when the reason for the change isn't obvious, and put issue references last (`Fixes #123`). Mark breaking changes with `!` (`feat(plugin)!: ...`) plus a `BREAKING CHANGE:` footer.
- No hardcoded UI strings. Add each key to `mygo/internal/ui/l10n/arb/app_zh.arb` (the template, with an `@description`) and to every other `.arb` file in the same change, plus its accessor in `mygo/internal/ui/l10n/keys.go`; `go test ./internal/ui/l10n` checks them. Never leave a locale to fall back silently.
- `app_zh_Hant.arb` uses Taiwan/Hong Kong wording, not a character-by-character conversion of Simplified Chinese (e.g. 影片 not 視頻, 設定 not 設置).
- Keep `landing/src/i18n/zh.ts` and `en.ts` in sync: changing copy in one means changing the other.
- Don't size layouts to Chinese text. German and Russian strings can be 2–3× longer, so buttons and menus must fit or truncate cleanly.
- Format dates, numbers and durations with the helpers of `mygo/internal/ui/l10n/format.go` for the current locale; don't build them by string concatenation.
- Release notes are bilingual (Chinese and English). Reply to issues in the language the reporter used.
- Landing page lives in `landing/` (Astro + React, static). Use Node 24: `cd landing && npm install && npm run dev` / `npm test` / `npm run build` (output `landing/dist`). Pages live at `/zh/` and `/en/`; `/` is redirected by `landing/worker/index.js` (cookie `lang`, then `Accept-Language`, default en). Deploy with `npm run deploy` (Cloudflare Worker `yesplaymusic-landing`, static assets, custom domain yesplaymusic.0xtangerine.com; needs `wrangler login`). Copy is in `landing/src/i18n/{zh,en}.ts`; downloads follow the latest published GitHub release via `landing/src/lib/site.ts`.
