# Contributing to `mygo-ink-ui`

本文档面向本组件库的维护者与协作者，沉淀设计契约红线、目录职责、开发工具链与验收流程，确保多人或多轮 AI 会话协作时风格不跑偏。

## 核心开发准则（与 `DESIGN.md` v1.0 对齐）

1. **零硬编码色值**：`ink/actions`、`ink/forms`、`ink/data`、`ink/navigation`、`ink/overlay`、`ink/feedback` 内严禁直接写 `ui.Hex`、`ui.RGB` 或 `ui.RGBA`，必须统一从 `theme.Palette` 读取。
2. **严格 `0px` 直角**：所有控件、卡片、输入框、聚焦框与浮层圆角必须为 `0`。
3. **显式四级投影**：
   - `ElevationSM`（`2px` 实心深）：按钮、复选框、列表选中浮起项
   - `ElevationMD`（`3px` 实心 `22%`）：常规卡片
   - `ElevationLG`（`5px` 半调 `56%`）：主阅读面板、浮卡
   - `ElevationXL`（`8px` 半调 `34%`）：`Modal`、`Drawer`、`Toast` 等顶层浮层
4. **暗色模式纪律**：使用比背景更深的 `Border`（`#090909`）与 `Shadow*`，配合 `1px` `BorderSubtle` / `ControlRim` 内沿提边，禁用刺眼亮白边框。
5. **页眉分割线内缩**：卡片或弹窗页眉的半调装饰带与底部分割线必须内缩 `bw`（暗色至少 `1.5px`），严禁溢出外框。
6. **无障碍与状态完整**：每个交互控件必须设置 `Role(...)`、`Label(...)`、`FocusRingColor(pal.Accent)`，并覆盖 `Hovered` / `Pressed` / `Focused` / `Disabled`（45° 斜线 `pal.HatchInk`）状态；正文容器需支持 `.Selectable()`。
7. **图标规范**：统一放在 `ink/icon`，使用 `ui.Path` 几何绘制，禁止用 Emoji 或 Unicode 符号替代图标。
8. **按钮文字对齐**：按钮标签必须调用 `.SingleLine()`；Windows `12px` 紧凑按钮保留 `-0.5px` 光学垂直校准。

## 目录职责

- `ink/theme`：唯一允许定义色值 hex 的地方；包含 WCAG AA 对比度断言。
- `ink/texture`：原生 Go Fragment Shader（`45°` 半调、Risograph 颗粒）与确定性无缝棉纸位图。
- `ink/icon`：纯矢量几何图标。
- `ink/actions` / `forms` / `data` / `navigation` / `overlay` / `feedback`：按职能拆分的组件子包。
- `cmd/storybook`：单组件交互目录（`mygo.json` 默认入口）。
- `cmd/spec`：与 `DESIGN.md` 同步的设计规范长页。
- `examples/`（规划中）：真实业务案例（`dashboard` / `mobile`）。

## 环境与常用命令

本模块依赖 `github.com/egoist/mygo v0.10.0`，要求 Go `>= 1.27.3`。若系统默认 Go 版本较低，可将已缓存的 Go 1.27.4 工具链放在 `PATH` 最前：

```powershell
$env:PATH="C:\Users\Yoki\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.4.windows-amd64\bin;$env:PATH"
```

```powershell
# 运行全部单元测试（含 WCAG AA 对比度、Shader 编译与组件交互测试）
go test -v ./...

# Go 静态检查 + MyGo 原生 UI 生命周期检查
mygo vet .

# 启动 Storybook 热重载窗口
mygo dev

# 启动设计规范文档长页
go run ./cmd/spec
```

## 视觉验收流程（`ui.NewTester`）

由于 `impeccable detect` 和 `impeccable live` 仅面向 Web DOM，原生 MyGo 组件统一使用 `ui.NewTester` 无头渲染快照进行视觉回归审查：

```powershell
$env:INK_SNAPSHOT_DIR = ".\snapshots"
go test -v ./cmd/storybook ./cmd/spec
```

检查要点：
- **1180×820**（标准）与 **920×620**（最小窗宽）下无溢出、无截断、无孤字。
- **日间与暗色** 双模式下分割线无溢出、次级按钮视觉体积平衡。
- **Native UI Inspector**（开发窗口按 `F12` / `Ctrl+Shift+I`，点选按 `Ctrl+Shift+C`）用于核对真实 GPU / DirectWrite 渲染下的元素位置与源码行号。

## 与 `DESIGN.md` 同步

任何新增组件或 Token 变更完成后：
1. 同步更新 [DESIGN.md](DESIGN.md) 与 `cmd/spec`。
2. 在 `cmd/storybook` 中注册对应 Story 与交互控件。
3. 在对应子包补充 `*_test.go` 交互单元测试。
4. 执行 `Select-String` 扫描确认 `ink/`（除 `ink/theme`）与 `cmd/` 无新增硬编码色值。

> 提示：在新开 AI 会话中如需将上述偏好持久化到个人全局记忆，可手动运行 `/learn`。
