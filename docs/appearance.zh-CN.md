# 外观插件开发指南

[English](appearance.md) | 简体中文

**外观插件**（`"kind": "appearance"`）是**纯数据**包，可以自定义 YesPlayMusic 的配色、字体、图标、图片、组件选项以及整块界面的声明式布局模板。没有声明的部分会自动回退到应用内置界面。

> 安全说明：外观插件不会执行任何 JavaScript，不启动独立引擎，也不能申请网络、进程、IPC 或存储权限。安全边界弹窗（安装/更新、登录提示、危险确认、以及申请了 `permissions.process` 的插件设置）和 15 秒确认条始终强制使用内置外观（**受信任界面**）；**设置**页不可被模板替换、自动禁用自定义 `shell` 模板，且对比度过低时自动回退到内置可读配色。详见 [SECURITY.zh-CN.md](../SECURITY.zh-CN.md#外观插件)。

## 快速开始

在文件夹中放入 `plugin.json` 和 `appearance.json`：

`plugin.json`

```json
{
  "id": "yourname.paper",
  "kind": "appearance",
  "name": "暖纸",
  "version": "1.0.0",
  "minAppVersion": "3.0.0",
  "description": "柔和纸色、利落圆角与停靠式底栏。",
  "author": "Your Name",
  "appearance": "appearance.json"
}
```

`appearance.json`

```json
{
  "schema": 1,
  "variants": [
    {
      "id": "light",
      "name": "纸白",
      "base": "light",
      "tokens": {
        "colors": {
          "ground": "#F4EFE6",
          "surface": "#ECE5D8",
          "raised": "#E2D9C8",
          "ink": "#2B2620",
          "muted": "#6B6256",
          "accent": "#B4532A"
        },
        "shape": { "corner": "rounded", "radiusScale": 0.6, "borderWidth": 1 },
        "motion": { "durationScale": 0.8, "bounce": 0.0, "pageTransition": "fade" }
      }
    },
    {
      "id": "dark",
      "name": "墨黑",
      "base": "dark",
      "tokens": {
        "colors": { "ground": "#121316", "surface": "#1A1C21", "accent": "#7AA2F7" }
      }
    }
  ],
  "components": {
    "playerBar": { "style": "docked", "height": 68, "progress": "edge" }
  }
}
```

在 **设置 → 插件 → 安装插件** 安装（支持 GitHub 链接、`.zip`、`plugin.json` 链接或本地文件夹），然后在 **设置 → 通用 → 外观主题** 中启用。

## 清单规则（`plugin.json`）

当 `"kind": "appearance"` 时：
- **禁止**声明 `main`、`permissions`、`settings`、`navigation` 和 `playback`（解析与安装阶段直接拒绝）。
- `appearance` 默认为 `appearance.json`，必须是插件目录内的安全相对 `.json` 路径。
- 任何在 `appearance` 和 `code` 之间切换类型的更新都会阻止自动更新，并在安装弹窗中显示醒目警告。

## 文件白名单与限制

| 类别 | 允许的文件 | 限制 |
| --- | --- | --- |
| 数据 | `.json` | 单个 ≤ 1 MB |
| 位图 | `.png`、`.jpg`、`.jpeg`、`.webp` | ≤ 4 MB，解码前校验文件头尺寸 ≤ 4096 × 4096 |
| 矢量图标 | `.svg` | ≤ 512 KB，≤ 256 个元素；严格静态几何标签白名单（禁止 DTD/ENTITY、`<script>`、`<foreignObject>`、`<use>`、`<style>`、`<filter>`、`on*` 事件与外部 `href`/`url()`） |
| 字体 | `.ttf`、`.otf` | 单个 ≤ 4 MB，最多 8 个；校验独立 sfnt 结构（禁止内嵌 `SVG ` 与位图字体表）；仅在启用时解析 |
| 文档 | `.md`、`.txt`、`LICENSE*` | ≤ 256 KB |
| 整包 | — | 总大小 ≤ 20 MB，最多 500 个文件，目录深度 ≤ 8，禁止符号链接 |

包含任何白名单外的文件（如 `.js`、`.wasm` 或原生二进制）会在安装和加载时被拒绝。

## 设计 Token、组件与界面模板

- **Tokens**：支持 `colors`、`swatches`、`cover`（专辑封面取色开关与强度）、`type`（字重偏移、字号缩放、字距、CJK 字重开关）、`shape`（`squircle`/`rounded`/`sharp`、圆角缩放、描边）和 `motion`（时长缩放、回弹、切页动画）。
- **字体 / 图标 / 图片**：`fonts` 支持系统字体或打包 `.ttf`/`.otf`；`icons` 按图标名称覆盖 `Ico`；`images` 声明可供模板引用的本地图片。
- **组件选项（`components`）**：支持 `rail`、`playerBar`（含 `floating` / `docked`）、`trackRow`、`cards`、`nowPlaying`、`artistPage`（`discography`: `shelf` / `grid`）、`library`（`artists`: `cloud` / `grid`）和 `density`。
- **用户可配选项（`options`）**：可在 `appearance.json` 顶层声明 `options` 数组（支持 `select` 与 `boolean` 类型），通过 `target` 指向任意 `components.*` 字段；用户可在「设置 → 插件」中打开该外观插件的设置弹窗进行调整，标签与说明均支持通过 `locales/<lang>.json` 本地化。
- **界面模板（`surfaces`）**：可替换 `shell`、`rail`、`playerBar`、`nowPlaying`、`trackRow`、`albumCard`、`playlistCard`、`artistBubble`、`pageHeader`、`toast`。`shell` 必须包含且仅包含一个 `slot.page` 且至少包含一个 `nav.settings`。条件表达式与 `onTap` 动作均受严格白名单与复杂度上限约束。

## 恢复与安全模式

- 启用新外观后会弹出不可伪造的 15 秒 **「保留这个外观吗？」** 提示条，倒计时结束后默认保持新外观，期间可一键点击**还原**。
- 随时按 `Cmd/Ctrl + ,` 可打开**设置**页面（不可被模板替换，低对比度外观会自动回退内置可读配色）。
- 启动时传入 `--safe-mode` 可在当前会话中临时禁用自定义外观（不清除已保存偏好）。
- 模板渲染出错时对应界面会自动回退到内置实现；单次会话失败 3 次会自动关闭自定义外观。
