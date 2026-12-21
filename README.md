# mygo-ink-ui

面向 **[MyGo (`mygo.run`)](https://mygo.run) Native UI** 的纯 Go 桌面组件库。  
设计语言融合 **0px 直角 Neubrutalism、电子墨水屏克制配色、45° 半调网点与细腻棉纸粉粒质感**，同时提供 **中性棉纸（日间）** 与 **纯中性炭黑（夜间）** 双模式。

## 特性

- **纯 Go GPU 渲染**：无 WebView / HTML / CSS 依赖；`45°` 半调网点、Risograph 颗粒与纸纹均由 MyGo `ui/shader` 和无缝缓存位图原生绘制。
- **按职能拆分清晰的子包**：只引入你需要的包，边界明确。
- **双模式与 WCAG AA 校验**：全部组件只读取 `theme.Tokens`，零硬编码色值，关键文字对比度通过单元测试校验。
- **四级物理高度阴影**：`sm`（近·深实心）→ `md`（中·22% 淡实心）→ `lg`（远·深半调）→ `xl`（更远·稀疏淡半调，用于模态框/抽屉/通知）。

## 安装

要求 Go `>= 1.27.3` 与 `github.com/egoist/mygo v0.10.0`。

```bash
go get github.com/iamyoki/mygo-ink-ui
```

> 发布提示：模块路径已配置为 `github.com/iamyoki/mygo-ink-ui`，在尚未推送到 GitHub 前，本地开发可直接通过 `go.mod` 的 `replace` 指令引用。

## 快速上手

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/iamyoki/mygo-ink-ui/ink/actions"
	"github.com/iamyoki/mygo-ink-ui/ink/data"
	"github.com/iamyoki/mygo-ink-ui/ink/texture"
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
				ui.Column(c).Fill().Background(t.Palette.Background).
					DrawOver(func(p *ui.Painter, r ui.Rect) {
						texture.DrawPaperGrain(p, r, t.Palette.Dark, t.GrainOpacity)
					}).
					Padding(24).Gap(16).Children(func() {
						data.Card(c, t, data.CardOptions{
							Variant:    data.CardElevated,
							Elevation:  theme.ElevationLG,
							IndexLabel: "DOC-01",
						}, func() {
							ui.Text(c, "Welcome to mygo-ink-ui").FontSize(22).Bold()
							actions.Button(c, t, "开始使用", actions.Options{
								Variant: actions.Primary,
							})
						})
					})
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
| `ink/theme` | `Tokens`, `Palette`, `LightPaper()`, `DarkCarbon()`, `Elevation` | 双模式 Token、四级投影与对比度计算 |
| `ink/texture` | `DrawHalftone`, `DrawElevationShadow`, `DrawRisographWash`, `DrawPaperGrain` | 原生 Go Fragment Shader 与无缝棉纸粉粒 |
| `ink/icon` | `Check`, `Close`, `Search`, `Sun`, `Moon`, `Bookmark`, `Doc`, `Print`, `Info`, `AlertTriangle`, `Layers`, `Sliders` | 统一笔触几何矢量图标 |
| `ink/actions` | `Button`, `IconButton` | Primary / Secondary / Ghost / Danger |
| `ink/forms` | `Input`, `Checkbox`, `Toggle` | 凹陷输入框、方形复选框、半调轨开关 |
| `ink/data` | `Card`, `Badge`, `Progress`, `Divider`, `DividerLabeled` | 裁纸卡片、双线印章、精密刻度进度条、分隔线 |
| `ink/navigation` | `Tabs` | 三面裁纸书签标签栏 |
| `ink/overlay` | `Modal`, `Drawer`, `Tooltip` | 模态对话框、贴边抽屉（`ElevationXL`）、提示签 |
| `ink/feedback` | `Alert`, `Toast` | 行内语义提示条、浮动通知卡片（`ElevationXL`） |

## 主题切换

- **日间**：`theme.LightPaper()` — 中性棉纸 `#F9F9F6` / `#ECEBE7` × 钴蓝 `#1E4FE0` × `6.8%` 粉粒
- **暗色**：`theme.DarkCarbon()` — 纯中性炭灰 `#161616` / `#202020` × 深于背景的 `#090909` 边框与暗影 × `4.2%` 粉粒
- **自定义纸纹 / 阴影方向**：`t.WithGrainOpacity(0.05)`、`t.WithShadowDirection(theme.ShadowDown)`

## 预览组件与设计规范

```bash
# 打开 Storybook 组件目录（默认入口，支持热重载）
mygo dev

# 或用浏览器 WASM 模式预览
mygo dev -web

# 打开与 DESIGN.md v1.0 同步的设计规范长页
go run ./cmd/spec
```

更多开发准则、测试与视觉验收流程见 [CONTRIBUTING.md](CONTRIBUTING.md)；设计系统完整契约见 [DESIGN.md](DESIGN.md)。

## 路线图

- **P2 表单与数据增强**：`TextArea`、`Radio`、`Select / Dropdown`、`Slider`、`Table`、`Sidebar`、`EmptyState`
- **P3 完整案例**：`examples/dashboard`（桌面仪表盘）与 `examples/mobile`（移动端应用）

## License

MIT（待发布时补充 LICENSE 文件）
