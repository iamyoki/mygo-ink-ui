# Contributing to `mygo-ink-ui`

本文档提供本仓库（v2.0）的目录职责、工具链命令、快照验收与规范入口。

- 视觉令牌、几何、边框、投影、排印与反模式红线以 [DESIGN.md](DESIGN.md) 为唯一事实源。
- 面向代码审查的 Go / MyGo 工程规范见 [CODING_STANDARDS.md](CODING_STANDARDS.md)。
- 硬性机械红线（零硬编码色值、浮层阴影绘制顺序、Shader 局部坐标、废弃术语/包名）由 `ink/guardrail_test.go` 在 `go test ./...` 中自动拦截。

## 目录职责

| 路径 | 职责 |
| --- | --- |
| `ink/theme` | 唯一允许定义色值 hex 的包；提供 `Tokens`、`WithAlpha` 与 WCAG AA 对比度断言 |
| `ink/vfx` | 按机制组织的双轨制视效原语（`Texture` / `Shadow` / `Gradient` / `Image` / `Filter`） |
| `ink/lucide` | `//go:generate` 生成的 `*ui.SVG` 图标包（`sync.Once` 懒解析） |
| `ink/actions` / `forms` / `data` / `navigation` / `overlay` / `feedback` | 语义组件子包（Props API，返回原生 `ui.Element`） |
| `cmd/storybook` | 单组件交互目录（`mygo.json` 默认入口） |
| `cmd/spec` | 与 `DESIGN.md` v2.0 同步的设计规范长页 |
| `cmd/gen-lucide` | `ink/lucide` 代码生成器 |

## 环境与常用命令

依赖 `github.com/egoist/mygo v0.10.0`，要求 Go `>= 1.27.3`。若系统默认 Go 版本较低，可将已缓存的 Go 1.27.4 工具链放在 `PATH` 最前：

```powershell
$env:PATH="C:\Users\Yoki\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.4.windows-amd64\bin;$env:PATH"
```

```powershell
# 静态检查 + 全部单元测试（含 WCAG AA 对比度、Shader 编译、红线守卫与交互测试）
go vet ./...
go test ./...

# 启动 Storybook 热重载窗口
mygo dev

# 启动设计规范文档长页
go run ./cmd/spec

# 重新生成 ink/lucide 图标包
go generate ./ink/lucide
```

## 视觉验收流程（`ui.NewTester`）

由于 `impeccable detect` 仅面向 Web DOM，原生 MyGo 组件统一使用 `ui.NewTester` 无头快照与 Native Inspector 验收：

```powershell
# 导出全部 Storybook 快照
$env:INK_SNAPSHOT_DIR = ".\snapshots"
go test -v ./cmd/storybook ./cmd/spec

# 仅导出指定 Story 快照（支持逗号分隔 slug）
$env:INK_SNAPSHOT_DIR = ".\snapshots"
$env:INK_SNAPSHOT_STORY = "select,menu"
go test -v ./cmd/storybook
```

- 在开发窗口按 `F12` / `Ctrl+Shift+I` 打开 Native UI Inspector（`Ctrl+Shift+C` 点选元素）。
- 视觉审查与问题排查可结合 `/impeccable audit`（源码级原生审计）与 `/impeccable critique`（基于快照的设计审查）。

## 提交流程

新增或修改组件后：
1. 同步更新 [DESIGN.md](DESIGN.md)（如涉及视觉契约变化）及 `cmd/storybook`。
2. 在对应子包补充 `*_test.go` 交互单元测试（浮层需覆盖展开态与命中测试）。
3. 确认 `go vet ./...` 与 `go test ./...` 全绿。
