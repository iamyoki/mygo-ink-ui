# mygo-ink-ui

面向 **[MyGo (`mygo.run`)](https://mygo.run) Native UI** 的纯 Go 桌面组件库（v2.0）。  
设计语言为 **Sharp Print Brutalism × Restrained E-Ink**：严格 `0px` 直角、`1.5px` 默认边框与像素网格、扁平纸张堆叠层级、克制纸纹/底纹与仅用于浮层的 3 档垂直 IGN 渐隐阴影，提供 **亮色（LightPaper）** 与 **暗色（DarkCarbon）** 双模式。

## 特性

- **纯 Go GPU 渲染**：无 WebView / HTML / CSS 依赖；半调网点、抖动渐变、Risograph 洗底与纸纹均由 `ink/vfx` 原生着色器与无缝缓存位图绘制。
- **Props + 原生 `ui.Element` API**：全部组件接受可选尾参 `props ...XxxProps` 并直接返回原生 `ui.Element`（无 Builder 链式调用或 `.Render()`）。
- **原生 `*Base` 原语与 Lucide 图标**：表单与浮层优先基于 MyGo `v0.10.0` 原生 `*Base` 组件；图标由 `ink/lucide`（`//go:generate` 生成，`sync.Once` 懒解析）提供 `*ui.SVG`。
- **自动化规范防线**：零硬编码色值、WCAG AA 对比度、浮层阴影绘制顺序、Shader 局部坐标与废弃术语均由 `go test ./...` 自动校验。

## 安装

要求 Go `>= 1.27.3` 与 `github.com/egoist/mygo v0.10.0`。

```bash
go get github.com/iamyoki/mygo-ink-ui
```

## 快速上手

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
	t := theme.LightPaper() // 切换到暗色：theme.DarkCarbon()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Hello mygo-ink",
			Width:  960,
			Height: 640,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, t)
				data.Surface(c, func() {
					data.Card(c, func() {
						ui.Text(c, "Welcome to mygo-ink-ui").Font(t.Typography.Serif).FontSize(t.Typography.DisplaySize).Bold()
						actions.Button(c, "开始使用", actions.ButtonProps{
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

| 子包 | 内容 | 说明 |
| --- | --- | --- |
| `ink/theme` | `Tokens`, `Palette`, `LightPaper`, `DarkCarbon`, `Elevation`, `Resolve`, `WithAlpha`, `ContrastRatio` | 双模式 Token、3 档浮层投影、透明度工具与对比度校验 |
| `ink/vfx` | `Texture`, `Shadow`, `Gradient`, `Image`, `Filter`, `DrawHalftone`, `DrawFusedHalftone`, `DrawShadow`, `DrawPaperGrain`, `DrawScanProgress`, `NewFilterEffect` | 无状态、不依赖 Token 的视效原语；半调（网点/融合/星点）与 Bayer 两族共享同一墨屏 Shader Core |
| `ink/lucide` | `Sun()`, `Moon()`, `Search()`, `Check()`, `ArrowRight()`, ... | 由 `//go:generate` 从 `lucide-static` 生成的 `*ui.SVG` 图标包 |
| `ink/actions` | `Button`, `IconButton`, `ToggleButton` | Primary / Secondary / Ghost / Danger / Link |
| `ink/forms` | `Input`, `Checkbox`, `Switch`, `Slider`, `Select`, `RadioGroup`, `Textarea` | 表单控件（`Disabled` / `Warning` / `Error` 状态） |
| `ink/data` | `Surface`, `Card`, `Badge`, `Progress`, `DisplayBanner`, `Divider`, `Accordion` | 全局纸纹底面、扁平卡片、印章、扫描进度条、折叠面板 |
| `ink/navigation` | `Tabs`, `Segmented` | 索引卡页签与分段切换 |
| `ink/overlay` | `Modal`, `Drawer`, `TooltipCard`, `Popover`, `Menu` | 浮层容器与菜单（使用 `ElevationSM` / `ElevationLG`） |
| `ink/feedback` | `Alert`, `Toast` | 行内语义提醒与浮动通知（`ElevationMD`） |

## 主题切换

- **亮色**：`theme.LightPaper()` — `#ECEBE7` / `#F9F9F6` × 钴蓝 `#1E4FE0` × 默认 `6.8%` 纸纹
- **暗色**：`theme.DarkCarbon()` — `#161616` / `#202020` × 深于底色的 `#090909` 边框与暗影 × 默认 `4.2%` 纸纹
- **自定义**：`t.WithGrainOpacity(0.05)`

## 预览组件与设计规范

```bash
# 打开 Storybook 交互组件目录（默认入口，支持热重载）
mygo dev

# 或用浏览器 WASM 模式预览
mygo dev -web

# 打开与 DESIGN.md v2.0 同步的设计规范长页
go run ./cmd/spec
```

视觉规范契约见 [DESIGN.md](DESIGN.md)，工程审查规范见 [CODING_STANDARDS.md](CODING_STANDARDS.md)，协作与测试指南见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 路线图

- **P2 数据与布局增强**：`Table`、`Tree`、`Sidebar`、`EmptyState`
- **P3 完整案例**：`examples/dashboard`（桌面仪表盘）与 `examples/mobile`（移动端应用）

## License

MIT（待发布时补充 LICENSE 文件）
