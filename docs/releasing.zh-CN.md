# 发布流程

[English](releasing.md) | 简体中文

## 发一个新版本

`scripts/release/prepare.py` 可以帮忙做前两步：`notes` 从上个标签以来的提交起草更新日志，`bump <版本号>` 改两处版本号并把 `[Unreleased]` 移到新版本下，`check` 在打标签前检查版本号、更新日志和标签。它只改本地文件。

1. 改 `pubspec.yaml` 的 `version` 和 `lib/version.dart` 的 `appVersion`（`flutter test` 会检查两者一致）。
2. 在 `CHANGELOG.md` 里把 `[Unreleased]` 的内容移到新版本下面。
3. 提交，打标签并推送：

   ```sh
   git tag v3.0.1
   git push origin main v3.0.1
   ```

4. GitHub Actions 的 Release 工作流会为 macOS（Apple Silicon arm64、Intel x64）、Windows（x64、arm64）和 Linux（x64、arm64）构建安装包，创建一个**草稿** Release。下载装一下确认没问题，然后在 GitHub 上点 **Publish release**。发布并设为最新版本后，启用了 Sparkle / WinSparkle 的应用才能从 `releases/latest/download/appcast-*.xml` 收到更新；其他构建在 设置 → 关于 里提示新版本。Apple Silicon 保留 `appcast-macos.xml`，Intel 使用 `appcast-macos-x64.xml`。Windows x64 为了兼容已安装的应用保留 `appcast-windows.xml`，Windows arm64 使用 `appcast-windows-arm64.xml`；每个更新源都指向对应架构的安装包。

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

生成方法（在 Mac 上，先 `flutter build macos` 一次，让 CocoaPods 装好 Sparkle）：

```sh
# Sparkle：生成后私钥存在登录钥匙串里，-x 导出到文件
macos/Pods/Sparkle/bin/generate_keys            # 打印公钥 → SPARKLE_PUBLIC_KEY
macos/Pods/Sparkle/bin/generate_keys -x sparkle_private.key   # 文件内容 → SPARKLE_PRIVATE_KEY

# WinSparkle：DSA 密钥
openssl dsaparam -genkey 2048 -out dsa_priv.pem  # 文件内容 → WINDOWS_DSA_PRIVATE_KEY
openssl dsa -in dsa_priv.pem -pubout -out dsa_pub.pem  # 文件内容 → WINDOWS_DSA_PUBLIC_KEY
```

配好之后，正式版会带上 `--dart-define=YPM_SPARKLE=true`，macOS 和 Windows 上由 Sparkle / WinSparkle 每天检查一次更新。自己编译的版本和 Linux 版本在 设置 → 关于 里检查 GitHub 上的最新版本。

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
- Action 的 `v2` 标签在 `.github/workflows/actions.lock` 中锁定到一个 commit。
  要使用更新的 v2 commit，运行 `gh actions-lock --relock`（GitHub CLI 扩展：
  `gh extension install github/gh-actions-lock`）并提交 lockfile。
- 清单由 [komac](https://github.com/russellbanks/Komac) 根据上一版 winget 清单
  加新安装包生成。如果生成的 PR 在 winget 校验中失败，需在该 PR 里手动修复——
  winget-releaser 没有逐字段覆盖的配置项。

### 官网自动部署（Cloudflare Workers）

`landing/` 的改动合入 `main` 或手动运行 `.github/workflows/landing.yml` 时，工作流会构建并部署官网到 Cloudflare Workers。未配置以下 Secrets 时工作流只执行构建检查，跳过部署。

| 名字 | 类型 | 内容 |
| --- | --- | --- |
| `CLOUDFLARE_API_TOKEN` | Secret | Cloudflare API Token（使用「Edit Cloudflare Workers」模板，范围选对应账户和域名 Zone） |
| `CLOUDFLARE_ACCOUNT_ID` | Secret | Cloudflare Dashboard → Workers & Pages 右侧显示的 Account ID |

## 本地出包

```sh
scripts/build-macos.sh arm64      # build/macos/packages/arm64/YesPlayMusic.app
scripts/build-macos.sh x64        # build/macos/packages/x64/YesPlayMusic.app
flutter build windows --release   # build\windows\x64\runner\Release\（arm64 机器上是 build\windows\arm64\runner\Release\）
flutter build linux --release     # build/linux/x64/release/bundle/（arm64 机器上是 build/linux/arm64/...）
```

Linux 构建需要：`clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`。Linux arm64 上请参照 [CI](../.github/workflows/ci.yml) 从 Git 标签安装 Flutter。运行时插件 `host.webSignIn` 还需要可选的 `libwebkit2gtk-4.1-0` 软件包；没有它 YesPlayMusic 本身仍能运行。

macOS 两种架构分别构建，不生成通用包。脚本可以透传 Flutter 构建参数，例如 `scripts/build-macos.sh x64 --build-name 3.0.1 --build-number 30001`。它会检查主程序仅包含指定架构，内置原生库也支持该架构，然后把应用复制到独立目录。直接运行 `flutter build macos --release` 时默认只构建当前 Mac 的架构。

Release 工作流分别生成 Apple Silicon 的 `-macos.dmg` / `-macos.zip` 和 Intel 的 `-macos-x64.dmg` / `-macos-x64.zip`。两者分别读取 `appcast-macos.xml` 和 `appcast-macos-x64.xml`，不会互相下载对方的更新包。CI 在对应架构的运行器上验证构建。

Windows x64 和 arm64 也分别在不同架构的运行器上原生构建。Release 资产包括 `YesPlayMusic-<版本>-windows-x64-setup.exe`、`YesPlayMusic-<版本>-windows-x64-portable.zip`、`YesPlayMusic-<版本>-windows-arm64-setup.exe` 和 `YesPlayMusic-<版本>-windows-arm64-portable.zip`。在上游 pub.dev 版本包含 ARM64 支持前，Windows arm64 暂时依赖 `pubspec.yaml` 里的 `media_kit_libs_windows_audio` Git override。Windows arm64 上不要下载仅支持 x64 的 Flutter SDK 压缩包，请参照 CI 克隆 Flutter 的发布标签。

固定版本的 media_kit CMake 脚本只用 MD5 校验下载的 libmpv 压缩包。CI 和 Release 构建会先运行 `scripts/verify-media-kit-libmpv.py <架构>`，把经过 SHA-256 校验的压缩包放到 CMake 预期的位置，插件随后会直接复用它。如果本地直接运行 `flutter build windows` 而没有先做这一步，仍然只能依赖上游较弱的 MD5 校验。
