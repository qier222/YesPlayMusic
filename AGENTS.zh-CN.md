# AGENTS.md

[English](AGENTS.md) | 简体中文

- 应用是 `mygo/` 下的 Go 版（基于 [MyGo](https://github.com/egoist/mygo)），Flutter 版已在 3.2 删除。见 [mygo/README.md](mygo/README.md)。
- 验证（在 `mygo/` 下）：`go vet ./...` 和 `go test -race ./...` 都必须通过，且各平台都要能编译（`CGO_ENABLED=0 GOOS=darwin|linux|windows GOARCH=amd64|arm64 go build .`）。用 `gofmt -w` 格式化改动的 Go 文件。测试实例带 `YPM_MUTE=1` 启动。
- 构建：Go 1.27.3 或更新版本（见 `mygo/go.mod`）；开发时在 `mygo/` 下运行 `go run .`，打包用 `mygo/scripts/package.sh macos-arm64|macos-x64|windows-x64|windows-arm64|linux-x64|linux-arm64`。libmpv 在运行时加载：macOS 用 Homebrew 的 `mpv`，Linux 用 `libmpv2`，Windows 把 `libmpv-2.dll` 放在 exe 旁边。
- 版本号只写在 `mygo/system.go` 的 `appVersion`；`mygo/scripts/package.sh` 从这里读取（`TestThePackagesTakeTheAppsVersion` 会检查）。
- 应用不内置在线音乐源：所有在线音乐源都由插件提供（见[插件开发指南](docs/plugins.zh-CN.md)）。新增源操作时，更新 `mygo/internal/plugin/source.go`（`Op` 常量和 `Source`）、`mygo/internal/model` 中的模型、`mygo/internal/app/online` 中的缓存请求和文档。
- 发布流程和所需的 Secrets 见[发布流程](docs/releasing.zh-CN.md)。
- 保持提交历史线性，不创建合并提交。更新分支时用 `git rebase main`，不要用 `git merge main`；合入 `main` 时用 `git merge --ff-only <branch>`（失败则先变基）。拉取用 `git pull --rebase`。
- 提交消息和代码注释用英文写。
- 提交消息遵循 Conventional Commits：`type(scope): summary`，例如 `fix(plugin): handle timeout when source is offline`。类型：`feat` `fix` `docs` `refactor` `perf` `test` `chore` `build` `ci`。范围可省略；建议用模块名（`player`、`plugin`、`music`、`cache`、`net`、`ui`、`l10n`、`mcp`、`landing`）。摘要用祈使句，不超过 72 个字符，不加句号。原因不明显时，空一行写正文，Issue 引用放在最后（`Fixes #123`）。破坏性变更用 `!` 标记（`feat(plugin)!: ...`），并加上 `BREAKING CHANGE:` 页脚。
- 不要硬编码界面文案。在同一改动中，把每个键加入 `mygo/internal/ui/l10n/arb/app_zh.arb`（模板，需要 `@description`）和所有其他 `.arb` 文件，并在 `mygo/internal/ui/l10n/keys.go` 加上对应函数；`go test ./internal/ui/l10n` 会检查。不要让任何语言静默回退。
- `app_zh_Hant.arb` 使用台湾、香港的用词，不要逐字转换简体中文（例如用「影片」不用「視頻」，用「設定」不用「設置」）。
- `landing/src/i18n/zh.ts` 与 `en.ts` 保持同步，改一份时也要改另一份。
- 布局不要按中文长度定死。德语和俄语文案可能长两到三倍，按钮和菜单需要放得下，或能妥善截断。
- 日期、数字和时长用 `mygo/internal/ui/l10n/format.go` 里的函数按当前语言区域格式化，不要拼接字符串。
- 发布说明用中英文写；用报告者使用的语言回复 Issue。
- 官网在 `landing/`（Astro + React，静态站点）。使用 Node 24：运行 `cd landing && npm install && npm run dev`，用 `npm test` 测试，用 `npm run build` 构建（输出到 `landing/dist`）。页面在 `/zh/` 和 `/en/`；`/` 由 `landing/worker/index.js` 重定向（先看 `lang` Cookie，再看 `Accept-Language`，默认 en）。用 `npm run deploy` 部署（Cloudflare Worker `yesplaymusic-landing`，静态资源，自定义域名 yesplaymusic.0xtangerine.com；需要 `wrangler login`）。文案在 `landing/src/i18n/{zh,en}.ts`；下载链接由 `landing/src/lib/site.ts` 从 GitHub 最新正式版获取。
