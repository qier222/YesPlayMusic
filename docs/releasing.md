# Releasing

English | [简体中文](releasing.zh-CN.md)

## Publish a new version

`scripts/release/prepare.py` can help with the first two steps: `notes` drafts a changelog from commits since the last tag, `bump <version>` updates `appVersion` in `mygo/system.go` and moves `[Unreleased]` to the new version, and `check` verifies the versions, changelog and tag before tagging. It only changes local files.

1. Update `appVersion` in `mygo/system.go`, the only place the version is written. The release workflow checks that the tag matches it.
2. Move the contents of `[Unreleased]` in `CHANGELOG.md` under the new version.
3. Commit, tag and push:

   ```sh
   git tag v3.0.1
   git push origin main v3.0.1
   ```

4. The GitHub Actions Release workflow builds the Go version's packages (`mygo/scripts/package.sh`) for macOS (Apple Silicon arm64 and Intel x64), Windows (x64 and arm64) and Linux (x64 and arm64), signs, notarizes and writes the appcasts, then creates a **draft** release. The asset names, appcast names, bundle identifier, installer AppId and update keys are those of 3.0/3.1, so installed Flutter versions update to it. Download and install the packages to check them, then click **Publish release**. Once published and marked latest, apps built with Sparkle or WinSparkle get updates from `releases/latest/download/appcast-*.xml`; other builds show new versions in Settings → About. Apple Silicon keeps `appcast-macos.xml`; Intel uses `appcast-macos-x64.xml`. Windows x64 keeps `appcast-windows.xml` for compatibility with installed apps; Windows arm64 uses `appcast-windows-arm64.xml`. Each feed points to the package for its own architecture.

   The website's download page reads the assets from GitHub's latest stable release. You don't need to redeploy the site for each release.

   The release's `latest.yml`, `latest-mac.yml` and `latest-linux.yml` are for the old 0.4.x Electron app. When it sees them it prompts users to download the new version from Releases, so don't delete them. The old code is on the `1.x` branch. If you publish a release from that branch, clear “Set as latest release” so the 3.x updater doesn't read the wrong release.

## Writing release notes

There are two related but distinct outputs:

- **`CHANGELOG.md`**: concise, durable entries. Bilingual on each bullet: Chinese first, then English after ` / ` on the same line. This is the long-term record, so keep bullets compact.
- **GitHub Release body**: user-facing narrative copy. Chinese first, then `---`, then a complete English version. Follow the 3.0/3.1 releases as the style reference.

Release body style:

- A friendly but polished intro paragraph; no marketing filler.
- Emoji-prefixed section titles, for example `### ✨ 新功能`, `### 🖥️ 系统集成`, `### 🔌 插件`, `### 💡 改进`, `### 🐛 修复`, `### ⚡ 性能`, `### 📦 下载` (English equivalents in the English half).
- Bold feature names where they help scanning.
- No separate "Highlights" section: put important items directly into the feature/system-integration/plugin/improvement/fix/performance section they belong to.

Writing rules:

- Write for users, not developers.
- Don't list CI, build, test, refactor or docs-only changes unless they are user-visible.
- Fold small or barely visible changes into concise umbrella bullets under Bug Fixes or Performance.
- Don't overclaim unverified fixes or platform support; if something is a workaround or mitigation, say so accurately.
- Keep Chinese and English equivalent in substance, even when phrasing differs naturally.
- The Downloads section must match what `.github/workflows/release.yml` actually builds; never claim platforms that have not merged or built.

Two automation notes:

- `scripts/release/prepare.py notes` is only a raw draft grouped from commit subjects — a starting point, never final copy.
- The Release workflow creates the draft release body from the `[x.y.z]` section of `CHANGELOG.md` plus download notes. When using richer narrative copy, paste it into the draft release body before publishing.

## Required secrets and variables

Add these under the repository's Settings → Secrets and variables → Actions. Without them, the workflow can still build packages, but won't sign or notarize them or enable native automatic updates.

### macOS signing and notarization

| Name | Type | Value |
| --- | --- | --- |
| `MACOS_CERTIFICATE_P12` | Secret | Export the “Developer ID Application” certificate and private key as a .p12, then run `base64 -i cert.p12 \| pbcopy` |
| `MACOS_CERTIFICATE_PASSWORD` | Secret | Password set when exporting the .p12 |
| `MACOS_SIGNING_IDENTITY` | Variable | Full certificate name, such as `Developer ID Application: Your Name (ABCDE12345)`. Find it with `security find-identity -v -p codesigning`. |
| `APPLE_API_KEY_P8` | Secret | Base64-encoded App Store Connect API key (.p8) |
| `APPLE_API_KEY_ID` | Secret | Key ID for that key |
| `APPLE_API_ISSUER_ID` | Secret | Issuer ID |

How to get them:

1. **Developer ID certificate**: in Xcode → Settings → Accounts → Manage Certificates, click + and choose “Developer ID Application” (requires the developer account's Account Holder or Admin role). Find the certificate in Keychain Access and export it with its private key as a .p12.
2. **App Store Connect API key**: go to [App Store Connect](https://appstoreconnect.apple.com/access/integrations/api) → Users and Access → Integrations → App Store Connect API, create a key with the Developer role, and download the .p8 (you can only download it once). Note the Key ID and the Issuer ID shown above the list.

### Automatic update signing keys

Update packages are signed with separate keys, unrelated to the Apple certificate. **If you lose the private key, installed apps can no longer receive updates.** Back it up.

| Name | Type | Value |
| --- | --- | --- |
| `SPARKLE_PUBLIC_KEY` | Variable | macOS (Sparkle) EdDSA public key |
| `SPARKLE_PRIVATE_KEY` | Secret | Matching private key |
| `WINDOWS_DSA_PUBLIC_KEY` | Variable | Windows (WinSparkle) DSA public key, full PEM |
| `WINDOWS_DSA_PRIVATE_KEY` | Secret | Matching private key, full PEM |

The keys of 3.0/3.1 must be kept: installed apps only accept updates signed with them. To make new keys (a new app only), on a Mac, after `mygo/scripts/updater.sh` has downloaded Sparkle:

```sh
# Sparkle: the private key is stored in the login keychain; -x exports it to a file
mygo/native/updater/build/bin/generate_keys            # prints the public key → SPARKLE_PUBLIC_KEY
mygo/native/updater/build/bin/generate_keys -x sparkle_private.key   # file contents → SPARKLE_PRIVATE_KEY

# WinSparkle: DSA keys
openssl dsaparam -genkey 2048 -out dsa_priv.pem  # file contents → WINDOWS_DSA_PRIVATE_KEY
openssl dsa -in dsa_priv.pem -pubout -out dsa_pub.pem  # file contents → WINDOWS_DSA_PUBLIC_KEY
```

Once configured, `package.sh` bundles Sparkle 2 (macOS, called through `mygo/native/updater`) or WinSparkle 0.8.1 (Windows) and builds with `-X main.updates=sparkle`. They check daily, as 3.1 did. Source builds and Linux builds show the newest GitHub version in Settings → About.

The macOS jobs run on GitHub's `macos-latest` runners; the Go version needs no particular Xcode (3.1's runner label `xcode-27` is no longer used).

### WinGet submission (winget-pkgs)

`.github/workflows/winget.yml` runs when a release is **published** and opens a
pull request at [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs)
for the new version. It needs one-time setup on the `qier222` account:

1. Create a **classic** personal access token at
   <https://github.com/settings/tokens/new> with the `public_repo` **and
   `workflow`** scopes (fine-grained tokens are not supported). The `workflow`
   scope lets the action sync the fork when upstream changes workflow files;
   without it the action occasionally fails and you must sync the fork manually.
2. Fork <https://github.com/microsoft/winget-pkgs> under the **qier222** account
   (default fork name `winget-pkgs`, keep it). If you ever fork it under a
   different account instead, set the action's `fork-user` input.
3. Add the token as a repository secret named `WINGET_TOKEN` under
   qier222/YesPlayMusic → Settings → Secrets and variables → Actions.

Notes:

- The action only runs when the release is *published* — draft release assets
  are not public, which is exactly why this is a separate workflow instead of a
  job in `release.yml` (releases stay drafts until manually published).
- The action is pinned to a commit hash; Dependabot opens PRs when
  winget-releaser updates (see `.github/dependabot.yml`).
- Manifests are generated by [komac](https://github.com/russellbanks/Komac) from
  the previous winget version plus the new installers. If the winget build
  validation fails on a generated PR, fix the manifest in that PR manually —
  winget-releaser has no per-field overrides.

### Flathub

The Flathub manifest of the Go version is `mygo/packaging/flathub/io.github.qier222.YesPlayMusic.yaml`: libmpv as in 3.1, then the app, built offline with Go's archive and the Go modules flatpak-go-mod lists. When a release is published, `.github/workflows/flathub.yml` fills in the tag and commit, runs `flatpak-go-mod -dest-pref mygo/ mygo` and keeps the manifest, `go.mod.yml` and `modules.txt` as the workflow artifact `flathub-<tag>`.

The update workflow of [flathub/io.github.qier222.YesPlayMusic](https://github.com/flathub/io.github.qier222.YesPlayMusic) still regenerates the Flutter manifest. For 3.2, copy the three files there (with a `<release>` entry in the metainfo) in a pull request, and change its `update.yml` to do the same as `flathub.yml`. Then set the repository variable `FLATHUB_UPDATE_GO` to `true`, and `flathub.yml` triggers it again on each release (with `WINGET_TOKEN`, which needs write access there).

The MPRIS name of the Go version is `org.mpris.MediaPlayer2.YesPlayMusic` (3.1's was lower case); the manifest owns it and its `.instance<n>` names.

### Automatic website deployment (Cloudflare Workers)

When changes under `landing/` land on `main`, or when you run `.github/workflows/landing.yml` manually, the workflow builds and deploys the website to Cloudflare Workers. Without the following secrets, it builds the site but skips deployment.

| Name | Type | Value |
| --- | --- | --- |
| `CLOUDFLARE_API_TOKEN` | Secret | Cloudflare API token (use the “Edit Cloudflare Workers” template and scope it to the appropriate account and domain zone) |
| `CLOUDFLARE_ACCOUNT_ID` | Secret | Account ID shown on the right in Cloudflare Dashboard → Workers & Pages |

## Build packages locally

```sh
cd mygo
scripts/package.sh macos-arm64     # on a Mac: YesPlayMusic-<v>-macos.zip and .dmg
scripts/package.sh macos-x64       # on a Mac too: -macos-x64.zip and .dmg
scripts/package.sh windows-x64     # anywhere with bsdtar: the folder and -portable.zip
scripts/package.sh windows-arm64
scripts/package.sh linux-x64       # anywhere: -linux-x64.tar.gz
scripts/package.sh linux-arm64
```

They go to `/tmp/ypm-dist` unless a second argument names a folder. Without keys the packages are signed ad hoc (macOS) and have no automatic updates; the comments at the top of `package.sh` list the variables release.yml sets. With `ISCC` (Inno Setup's compiler) set, on Windows, the Windows targets also make `-setup.exe` from `mygo/packaging/windows/installer.iss`, which keeps 3.1's AppId, install folder and AppUserModelID, and removes what the Flutter version left there.

macOS packages need macOS 13 or later (Go's linker), where 3.1 needed 12; their appcast says so (`minimumSystemVersion`), so 3.1 on macOS 12 is not offered the update. They carry [libmpv built from pinned sources](../mygo/packaging/macos/mpv/README.md), the Dynamic Island, the audio tap and, with the key, Sparkle. Publish the matching libmpv source archive alongside the binary packages. Each architecture is its own package and feed.

The Linux tarball has the program, the desktop entry, the icon and a README; it needs libmpv (`libmpv2`), GTK 4.14 or later and, for web sign-in, WebKitGTK 6.0, so Ubuntu 22.04 is no longer supported.
