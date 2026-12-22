# Storybook uses a two-column shell and Usage above Examples

The Storybook shell is two columns: a full-height **Sidebar** on the left with the brand header at its top, and the scrollable **Main** column on the right. There is no full-width top bar; the theme toggle is fixed at the window's top-right corner.

Each story renders a single interactive **Usage Card** followed by read-only **Example Cards**, with the **Example Matrix** as the first Example and extra top margin on `Examples` for a clear paragraph break. Inside the Usage Card, the preview and live **Code Panel** stack in the left column while the **Controls Panel** spans the full height of the right column, giving controls more vertical room. Only Usage owns controls, resolved through a single state → Props → snippet path so preview and code cannot drift; Example cards stay stable presets.

Every **Code Panel** is collapsed by default to a two-line gradient-masked preview with a centered `查看代码` trigger. Activating it expands the full snippet; `查看代码` / `收起代码` stays centered in the panel footer in both states instead of moving to a top-right header action. The Usage snippet updates live with the preview, while Example snippets stay read-only. This replaces parallel per-variant control blocks that competed visually with matrix strips and left code snippets hand-written and stale.
