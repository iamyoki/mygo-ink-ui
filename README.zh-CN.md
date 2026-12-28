# mygo-ink-ui

[English](README.md) | 简体中文

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/ui)

面向 **[MyGo (`mygo.run`)](https://mygo.run) Native UI** 的纯 Go 桌面组件库，设计语言为 **Sharp Print Brutalism × Restrained E-Ink**：严格 `0px` 直角裁切、`1.5px` 默认墨线边框与像素网格、扁平纸张堆叠层级、克制纸纹与仅用于浮层的 3 档垂直 IGN 渐隐投影，提供 **LightPaper** 与 **DarkCarbon** 双模式。

> [!TIP]
> 在浏览器中直接体验全部 **40 个交互组件模块**、实时 Bento **Overview** 首页以及同步的 **Design System** 设计规范：**[mygo-ink Storybook（GitHub Pages）](https://iamyoki.github.io/mygo-ink-ui/)**
>
> 为方便 AI Agent 与纯 HTML 阅读器访问，站点同时发布同源 Markdown 文档（[`README.md`](https://iamyoki.github.io/mygo-ink-ui/README.md)、[`README.zh-CN.md`](https://iamyoki.github.io/mygo-ink-ui/README.zh-CN.md)、[`DESIGN.md`](https://iamyoki.github.io/mygo-ink-ui/DESIGN.md)）和 [`llms.txt`](https://iamyoki.github.io/mygo-ink-ui/llms.txt)。

[![mygo-ink Storybook 概览（LightPaper 亮色）](docs/screenshots/overview-zh-light.png)](https://iamyoki.github.io/mygo-ink-ui/)

| DarkCarbon 暗色模式 | VFX Image — 半色调与 Bayer 抖动 |
| :---: | :---: |
| [![mygo-ink Storybook 概览（DarkCarbon 暗色）](docs/screenshots/overview-dark.png)](https://iamyoki.github.io/mygo-ink-ui/) | [![vfx.Image 半色调与 Bayer 抖动示例](docs/screenshots/vfx-image.png)](https://iamyoki.github.io/mygo-ink-ui/#/components/vfx-image) |

## 特性亮点

- **纯 Go GPU 渲染** — 零 WebView、HTML 或 CSS 依赖。半调网点、有序 Bayer 抖动、Risograph 洗底、渐变、阴影与纸纹均由 `ink/vfx` 着色器与无缝缓存纹理绘制。
- **Props + 原生 `ui.Element` API** — 所有组件接受可选尾参 `props ...XxxProps` 并直接返回原生 `ui.Element`（无 Builder 链式调用或 `.Render()`）。
- **原生 MyGo `*Base` 原语与 Lucide 图标** — 表单与浮层优先基于 MyGo `v0.10.0` 原生 `*Base` 控件构建；图标由 `ink/lucide`（`//go:generate` 生成，`sync.Once` 懒解析）提供 `*ui.SVG`。
- **语言无关设计** — 不内置 i18n 词库，也不耦合运行时 locale 状态（见 [ADR-0004](docs/adr/0004-locale-agnostic-components.md)）。所有可选兜底文案均通过显式 Props 配置，省略时回退为简洁英文。
- **自动化规范守卫** — `go test ./...` 自动校验：`ink/theme` 之外零硬编码色值、WCAG AA 对比度、单次浮层投影绘制顺序、Shader 局部坐标、`ink/` 非测试源码零 CJK 字面量及着色器编译。

## 环境要求

基于 `go.mod` 验证：

- **Go** `1.27.4`
- **MyGo** `github.com/egoist/mygo v0.10.0`

## 安装

```bash
go get github.com/iamyoki/mygo-ink-ui
```

## 快速上手

将下方代码保存为 Go 模块中的 `main.go` 并执行 `go run .`：

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/lucide"
	"github.com/iamyoki/mygo-ink-ui/ink/theme"
)

func main() {
	t := theme.LightPaper() // Switch to dark mode: theme.DarkCarbon()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Hello mygo-ink",
			Width:  960,
			Height: 640,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, t)
				data.Surface(c, func() {
					data.Card(c, func() {
						ui.Text(c, "Welcome to mygo-ink-ui").
							Font(t.Typography.Serif).
							FontSize(t.Typography.DisplaySize).
							Bold()
						actions.Button(c, "Get Started", actions.ButtonProps{
							Variant: actions.Primary,
							Icon:    lucide.ArrowRight(),
						})
					}, data.CardProps{
						Variant:    data.CardFlat,
						IndexLabel: "DOC-01",
					})
				}).Fill().Padding(24)
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## 包与组件一览

`ink/` 下共 9 个子包，`cmd/storybook` 覆盖 7 个分类、共 **40 个交互组件模块**：

| 子包 | 组件 / 关键 API | Story 模块数 | 说明 |
| --- | --- | --- | --- |
| `ink/theme` | `Tokens`, `Palette`, `Typography`, `Metrics`, `Motion`, `Elevation`, `LightPaper`, `DarkCarbon`, `FromUI`, `Resolve`, `Apply`, `Scoped`, `WithAlpha`, `ContrastRatio` | — | 双模式 Token、3 档仅浮层投影（`SM`、`MD`、`LG`）、WCAG AA 对比度工具 |
| `ink/lucide` | `*ui.SVG` 图标函数（`Sun`, `Moon`, `Search`, `Check`, `ArrowRight`, ...） | — | 通过 `go generate ./ink/lucide` 从 `lucide-static` 生成 |
| `ink/actions` | `Button`, `IconButton`, `ToggleButton`, `ButtonGroup` | 3 | `Primary` / `Secondary` / `Ghost` / `Danger` / `Link` 变体与共用外框 `ButtonGroup` |
| `ink/forms` | `Input`, `Checkbox`, `Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, `Combobox` | 10 | 统一 Form Frame（`Label`、`Description`、`Error`、`Disabled`、`Warning`），含独立 Form Frame 演示 |
| `ink/data` | `Surface`, `Card`, `Badge`, `Progress`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar`, `EmptyState`, `ListBox`, `Table`, `TagGroup` | 11 | 全局纸纹底面（`Surface`，无独立 Story）、卡片、印章、垂直 Bayer 扫描进度条、可排序键控表格、DiceBear/首字母头像 |
| `ink/navigation` | `Tabs`, `Segmented` | 2 | 索引卡页签与分段切换 |
| `ink/overlay` | `Modal`, `Drawer`, `TooltipCard`, `Popover`, `Menu` | 5 | 浮层容器与菜单（使用 `ElevationSM` / `ElevationLG` 与单次绘制阴影） |
| `ink/feedback` | `Alert`, `Toast`, `Spinner`, `Skeleton` | 4 | 行内提醒、浮动通知（`ElevationMD`）、几何加载器、半调骨架屏 DSL |
| `ink/vfx` | `Image`, `Texture`, `Gradient`, `Shadow`, `Filter`, `DrawHalftone`, `DrawFusedHalftone`, `DrawRisographWash`, `DrawDotField`, `DrawRadialGlowAt`, `DrawPaperGrain`, `DrawGradient`, `DrawGradientAt`, `DrawScanProgress`, `DrawShadow`, `DrawStylizedImage`, `DrawReveal`, `NewFilterEffect` | 5 | 不依赖 Token 的视效原语，围绕 **Halftone**（网点/融合/星点）与 **Bayer Dither** 两族着色器构建 |

### 全部 Story 模块索引（40）

- **ACTIONS（`ink/actions`，3）：** `Button`, `IconButton & Toggle`, `ButtonGroup`
- **FORMS（`ink/forms`，10）：** `Input`, `Checkbox & Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea`, `NumberField`, `CheckboxGroup`, `Combobox`, `Form Frame`
- **DATA（`ink/data`，11）：** `Card`, `Badge & Stamp`, `Progress & Scan`, `DisplayBanner`, `Divider`, `Accordion`, `Avatar`, `EmptyState`, `ListBox`, `Table`, `TagGroup`
- **NAVIGATION（`ink/navigation`，2）：** `Tabs`, `Segmented`
- **OVERLAY（`ink/overlay`，5）：** `Modal`, `Drawer`, `Tooltip`, `Popover`, `Menu`
- **FEEDBACK（`ink/feedback`，4）：** `Alert`, `Toast`, `Spinner`, `Skeleton`
- **VFX（`ink/vfx`，5）：** `Image`, `Texture`, `Gradient`, `Shadow`, `Filter`

## 语言无关组件说明

`ink/*` 组件包**不内置 i18n 词库**，也**不依赖运行时 locale 状态**（[ADR-0004](docs/adr/0004-locale-agnostic-components.md)）：

- 所有可见兜底文案均通过显式 Props 传入，省略时默认使用简洁英文（`Select` `Placeholder`、`Combobox` `EmptyText` / `Empty`、`ListBox` `EmptyText` / `Empty`、`Table` `Empty`）。
- 隐藏的无障碍标签保持英文。
- 主题预设采用中性标识符（`LightPaper` 与 `DarkCarbon`）。
- `ink/guardrail_test.go` 中的 `TestNoHardcodedCJKStrings` 自动拦截 `ink/` 非测试源码中的硬编码 CJK 字符串。

> [!NOTE]
> 本地化职责归属应用层。可通过 MyGo 原生 `SetLanguages` / `SetLocale`（参考 `cmd/storybook` 的 EN/ZH 切换实现）或任意 i18n 方案将翻译文案传入组件 Props。

## 主题切换

`ink/theme` 提供两套校准过的极性预设：

| 预设 | `Background` / `Surface` | `Accent` | `Border` | 默认纸纹 |
| --- | --- | --- | --- | --- |
| `theme.LightPaper()` | `#ECEBE7` / `#F9F9F6` | `#1E4FE0` | `#1A1C20` | `0.068`（`6.8%`） |
| `theme.DarkCarbon()` | `#161616` / `#202020` | `#3465F2` | `#090909` | `0.042`（`4.2%`） |

在视图根节点应用预设、限定子树作用域，或调整纸纹与动效设置：

```go
// 选择亮色或暗色极性
t := theme.LightPaper()
if isDark {
	t = theme.DarkCarbon()
}

// 可选调整（WithGrainOpacity 钳制在 [0, 0.12]）
t = t.WithGrainOpacity(0.05).WithInstantMotion(true)

// 应用到当前窗口上下文（组件通过 theme.FromUI 读取）
theme.Apply(c, t)

// 或仅应用于某个子树
theme.Scoped(c, t, func() {
	// 子节点通过 theme.FromUI(c) 继承 t
})
```

也可通过任意组件的 `XxxProps{Tokens: &t}` 显式传入，完整保留自定义的 `GrainOpacity` 与 `Motion` 设置。

## 本地开发与 Storybook

`cmd/storybook` 是唯一的交互组件目录与设计规范应用（`mygo.json` 默认入口）。启动后默认展示 **Overview** 首页，侧栏置顶 **Design System** 规范视图与全部 40 个 **Story 模块**，支持内联搜索（`Ctrl/Cmd+K` 或 `/`），右上角浮动控件提供 EN/中 与亮/暗模式切换。

```bash
# 运行 Storybook 桌面端
go run ./cmd/storybook

# 或使用 MyGo CLI 热重载开发
mygo dev

# 运行静态检查、单元测试、WCAG AA 对比度、着色器编译与守卫测试
go vet ./...
go test ./...

# 构建静态 WebAssembly 站点并打包同源文档与 llms.txt
go install github.com/egoist/mygo/cmd/mygo@v0.10.0
mygo build -platform web -o dist
go run ./cmd/pages-pack -web-dir dist/web -repo-dir . -base-url https://iamyoki.github.io/mygo-ink-ui/

# 重新生成 ink/lucide SVG 绑定
go generate ./ink/lucide
```

## 相关文档

- [设计系统（`DESIGN.md`）](DESIGN.md) — 已锁定的 v2.0 视觉契约（色板、浮层投影阶梯、排印、VFX 与拒绝的反模式）
- [编码规范（`CODING_STANDARDS.md`）](CODING_STANDARDS.md) — Go / MyGo 工程规则与审查分工
- [术语表（`GLOSSARY.md`）](GLOSSARY.md) — 领域统一词汇
- [架构决策记录（`docs/adr/`）](docs/adr/) — Storybook 布局（[ADR-0002](docs/adr/0002-storybook-usage-examples-layout.md)）、语言无关组件（[ADR-0004](docs/adr/0004-locale-agnostic-components.md)）
