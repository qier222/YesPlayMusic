# 发布流程

[English](releasing.md) | 简体中文

## 发一个新版本

`scripts/release/prepare.py` 可以帮忙做前两步：`notes` 从上个标签以来的提交起草更新日志，`bump <版本号>` 改 `mygo/system.go` 的 `appVersion`并把 `[Unreleased]` 移到新版本下，`check` 在打标签前检查版本号、更新日志和标签。它只改本地文件。

1. 改 `mygo/system.go` 的 `appVersion`，版本号只写在这一处。Release 工作流会检查标签和它一致。
2. 在 `CHANGELOG.md` 里把 `[Unreleased]` 的内容移到新版本下面。
3. 提交，打标签并推送：

   ```sh
   git tag v3.0.1
   git push origin main v3.0.1
   ```

4. GitHub Actions 的 Release 工作流会用 `mygo/scripts/package.sh` 为 macOS（Apple Silicon arm64、Intel x64）、Windows（x64、arm64）和 Linux（x64、arm64）构建 Go 版的安装包，签名、公证、生成 appcast，然后创建一个**草稿** Release。资产名、appcast 名、Bundle ID、安装包 AppId 和更新密钥都和 3.0/3.1 一样，已安装的 Flutter 版会直接更新到它。下载装一下确认没问题，然后在 GitHub 上点 **Publish release**。发布并设为最新版本后，启用了 Sparkle / WinSparkle 的应用才能从 `releases/latest/download/appcast-*.xml` 收到更新；其他构建在 设置 → 关于 里提示新版本。Apple Silicon 保留 `appcast-macos.xml`，Intel 使用 `appcast-macos-x64.xml`。Windows x64 为了兼容已安装的应用保留 `appcast-windows.xml`，Windows arm64 使用 `appcast-windows-arm64.xml`；每个更新源都指向对应架构的安装包。

   官网下载页会读取 GitHub 最新正式版的安装包，不用为每次发版重新部署网站。

   Release 里的 `latest.yml`、`latest-mac.yml`、`latest-linux.yml` 是给 0.4.x 旧版（Electron）看的：旧版检查到它们就弹窗提示去 Releases 页下载新版，别删。旧版代码在 `1.x` 分支；如果在那里发版，记得取消「Set as latest release」，不然 3.x 的自动更新会读错 Release。

## 撰写发布说明

发布说明有两份相关但不同的产物：

- **`CHANGELOG.md`**：简洁、长期留存的条目。每条双语：中文在前，` / ` 后接英文，写在同一行。这是长期档案，条目保持紧凑。
- **GitHub Release 正文**：面向用户的叙述文案。中文在前，`---` 分隔，之后是完整的英文版本。风格参照 3.0 / 3.1 的 Release。

Release 正文的风格：

- 开头一段友好但考究的引言，不要营销腔。
- 小节标题带 emoji，例如 `### ✨ 新功能`、`### 🖥️ 系统集成`、`### 🔌 插件`、`### 💡 改进`、`### 🐛 修复`、`### ⚡ 性能`、`### 📦 下载`（英文一半用对应英文标题）。
- 功能名按需加粗，方便扫读。
- 不设单独的「亮点」小节：重要条目直接放进它所属的新功能 / 系统集成 / 插件 / 改进 / 修复 / 性能小节。

写作规则：

- 为用户写，不是为开发者写。
- CI、构建、测试、重构、纯文档的改动不进发布说明，除非用户能直接感知。
- 细小或几乎无感的修复折叠进「修复」或「性能」下的概括性条目，不逐条展开。
- 不夸大未验证的修复或平台支持；规避性、临时性的措施要如实说明。
- 中英文在内容上对等，措辞可以各自自然。
- 「下载」小节必须和 `.github/workflows/release.yml` 实际构建的产物一致；没合并、没构建的平台不能写。

两个自动化相关的注意点：

- `scripts/release/prepare.py notes` 只是按提交标题分组的原始草稿，是起点，不是终稿。
- Release 工作流会用 `CHANGELOG.md` 里 `[x.y.z]` 小节加上下载说明生成草稿 Release 正文；使用更丰富的叙述文案时，发布前把它粘贴替换进草稿 Release。

## 需要配置的 Secrets 和 Variables

在仓库的 Settings → Secrets and variables → Actions 里添加。全都不配也能出包，只是不签名、不公证、不开自动更新。

### macOS 签名和公证

| 名字 | 类型 | 内容 |
| --- | --- | --- |
| `MACOS_CERTIFICATE_P12` | Secret | 「Developer ID Application」证书连同私钥导出的 .p12，再 `base64 -i cert.p12 \| pbcopy` |
| `MACOS_CERTIFICATE_PASSWORD` | Secret | 导出 .p12 时设的密码 |
| `MACOS_SIGNING_IDENTITY` | Variable | 证书的完整名字，例如 `Developer ID Application: Your Name (ABCDE12345)`，可以用 `security find-identity -v -p codesigning` 查 |
| `APPLE_API_KEY_P8` | Secret | App Store Connect API 密钥（.p8 文件）的 base64 |
| `APPLE_API_KEY_ID` | Secret | 这个密钥的 Key ID |
| `APPLE_API_ISSUER_ID` | Secret | Issuer ID |

获取方法：

1. **Developer ID 证书**：在 Xcode → Settings → Accounts → Manage Certificates 里点 + 选「Developer ID Application」（需要是开发者账号的 Account Holder 或 Admin）。然后在「钥匙串访问」里找到这个证书，连同私钥一起导出为 .p12。
2. **App Store Connect API 密钥**：[App Store Connect](https://appstoreconnect.apple.com/access/integrations/api) → 用户和访问 → 集成 → App Store Connect API，新建一个「Developer」权限的密钥，下载 .p8（只能下载一次），记下 Key ID 和页面上方的 Issuer ID。

### 自动更新的签名密钥

自动更新包用单独的密钥签名，和 Apple 证书无关。**私钥丢了，已安装的应用就再也收不到更新**，请备份好。

| 名字 | 类型 | 内容 |
| --- | --- | --- |
| `SPARKLE_PUBLIC_KEY` | Variable | macOS（Sparkle）EdDSA 公钥 |
| `SPARKLE_PRIVATE_KEY` | Secret | 对应的私钥 |
| `WINDOWS_DSA_PUBLIC_KEY` | Variable | Windows（WinSparkle）DSA 公钥，PEM 全文 |
| `WINDOWS_DSA_PRIVATE_KEY` | Secret | 对应的私钥，PEM 全文 |

必须继续用 3.0/3.1 的密钥：已安装的应用只接受用它们签名的更新。需要新密钥时（只适用于全新的应用），在 Mac 上先运行 `mygo/scripts/updater.sh` 下载 Sparkle，然后：

```sh
# Sparkle：生成后私钥存在登录钥匙串里，-x 导出到文件
mygo/native/updater/build/bin/generate_keys            # 打印公钥 → SPARKLE_PUBLIC_KEY
mygo/native/updater/build/bin/generate_keys -x sparkle_private.key   # 文件内容 → SPARKLE_PRIVATE_KEY

# WinSparkle：DSA 密钥
openssl dsaparam -genkey 2048 -out dsa_priv.pem  # 文件内容 → WINDOWS_DSA_PRIVATE_KEY
openssl dsa -in dsa_priv.pem -pubout -out dsa_pub.pem  # 文件内容 → WINDOWS_DSA_PUBLIC_KEY
```

配好之后，`package.sh` 会带上 Sparkle 2（macOS，经 `mygo/native/updater` 调用）或 WinSparkle 0.8.1（Windows），并用 `-X main.updates=sparkle` 构建，和 3.1 一样每天检查一次更新。自己编译的版本和 Linux 版本在 设置 → 关于 里检查 GitHub 上的最新版本。

macOS 任务跑在 GitHub 的 `macos-latest` 运行器上；Go 版不需要特定的 Xcode（3.1 用的 `xcode-27` 运行器标签不再使用）。

### WinGet 提交（winget-pkgs）

`.github/workflows/winget.yml` 在 Release **正式发布（published）** 时运行，
向 [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) 提交新版本的
清单 PR。需要在 `qier222` 账号上做一次性的配置：

1. 在 <https://github.com/settings/tokens/new> 创建 **classic** 个人访问令牌，
   勾选 `public_repo` **和** `workflow` 两个 scope（不支持 fine-grained token）。
   `workflow` scope 让 Action 能在上游改动 workflow 文件时同步 fork；
   没有它 Action 偶尔会失败，需要手动同步 fork。
2. 用 **qier222** 账号 fork <https://github.com/microsoft/winget-pkgs>
   （保持默认 fork 名 `winget-pkgs`）。如果 fork 到其他账号，
   需要设置 Action 的 `fork-user` 输入。
3. 在 qier222/YesPlayMusic → Settings → Secrets and variables → Actions 添加
   名为 `WINGET_TOKEN` 的仓库 secret，值为该令牌。

注意：

- Action 只在 Release *发布* 时运行——草稿 Release 的资产不公开下载，
  这正是它作为独立 workflow 而不是 `release.yml` 的一个 job 的原因
  （Release 在手动发布前一直是草稿）。
- Action 固定到 commit hash；winget-releaser 更新时 Dependabot 会开 PR
  （见 `.github/dependabot.yml`）。
- 清单由 [komac](https://github.com/russellbanks/Komac) 根据上一版 winget 清单
  加新安装包生成。如果生成的 PR 在 winget 校验中失败，需在该 PR 里手动修复——
  winget-releaser 没有逐字段覆盖的配置项。

### Flathub

Go 版的 Flathub 清单是 `mygo/packaging/flathub/io.github.qier222.YesPlayMusic.yaml`：libmpv 部分沿用 3.1，应用部分用 Go 的官方压缩包和 flatpak-go-mod 列出的 Go 模块离线构建。Release 发布后，`.github/workflows/flathub.yml` 填好标签和提交，运行 `flatpak-go-mod -dest-pref mygo/ mygo`，把清单、`go.mod.yml` 和 `modules.txt` 存成工作流产物 `flathub-<标签>`。

[flathub/io.github.qier222.YesPlayMusic](https://github.com/flathub/io.github.qier222.YesPlayMusic) 的 update 工作流仍然生成 Flutter 清单。3.2 需要把这三个文件（加上 metainfo 里的 `<release>`）以 PR 的形式放进那个仓库，并把它的 `update.yml` 改成和 `flathub.yml` 做同样的事。之后把仓库变量 `FLATHUB_UPDATE_GO` 设为 `true`，`flathub.yml` 每次发版就会重新触发它（用 `WINGET_TOKEN`，需要对那个仓库有写权限）。

Go 版的 MPRIS 名字是 `org.mpris.MediaPlayer2.YesPlayMusic`（3.1 是小写）；清单允许它占用这个名字和 `.instance<n>` 的名字。

### 官网自动部署（Cloudflare Workers）

`landing/` 的改动合入 `main` 或手动运行 `.github/workflows/landing.yml` 时，工作流会构建并部署官网到 Cloudflare Workers。未配置以下 Secrets 时工作流只执行构建检查，跳过部署。

| 名字 | 类型 | 内容 |
| --- | --- | --- |
| `CLOUDFLARE_API_TOKEN` | Secret | Cloudflare API Token（使用「Edit Cloudflare Workers」模板，范围选对应账户和域名 Zone） |
| `CLOUDFLARE_ACCOUNT_ID` | Secret | Cloudflare Dashboard → Workers & Pages 右侧显示的 Account ID |

## 本地出包

```sh
cd mygo
scripts/package.sh macos-arm64     # 在 Mac 上：YesPlayMusic-<版本>-macos.zip 和 .dmg
scripts/package.sh macos-x64       # 也在 Mac 上：-macos-x64.zip 和 .dmg
scripts/package.sh windows-x64     # 有 bsdtar 的任何系统：文件夹和 -portable.zip
scripts/package.sh windows-arm64
scripts/package.sh linux-x64       # 任何系统：-linux-x64.tar.gz
scripts/package.sh linux-arm64
```

默认输出到 `/tmp/ypm-dist`，第二个参数可以指定目录。没有密钥时 macOS 包是临时签名（ad hoc），也没有自动更新；`package.sh` 开头的注释列出了 release.yml 设置的变量。在 Windows 上设了 `ISCC`（Inno Setup 编译器）时，Windows 目标还会用 `mygo/packaging/windows/installer.iss` 生成 `-setup.exe`，它沿用 3.1 的 AppId、安装目录和 AppUserModelID，并删掉 Flutter 版留在安装目录里的文件。

macOS 包需要 macOS 13 或更新（Go 链接器的要求），3.1 是 12；appcast 写明了这一点（`minimumSystemVersion`），macOS 12 上的 3.1 不会收到这次更新。包里带着[由固定版本源码构建的 libmpv](../mygo/packaging/macos/mpv/README.md)、灵动岛、音频 tap，有密钥时还有 Sparkle。发布时同时提供对应的 libmpv 源码包。两种架构分别出包、分别有更新源。

Linux 压缩包里有程序、桌面文件、图标和 README；需要 libmpv（`libmpv2`）、GTK 4.14 或更新，网页登录还需要 WebKitGTK 6.0，因此不再支持 Ubuntu 22.04。
