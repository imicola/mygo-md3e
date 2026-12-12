# 2026-12-12 全仓视觉校准记录

基线 `412e065`，Linux amd64，Go 1.27.5，CGO 关闭。以桌面密度、数据可读性和交互反馈为优先级。规范出处和取舍见[扩展视觉指南](extension-design.md)。本次结论来自源码、无头渲染、截图抽查和自动化测试，不代表 Google 认证或逐平台真机验收。

## 读数与布局

| 基线，520 DIP | 校准后，同一数据 |
|---|---|
| ![调整前](assets/monitor-before.png) | ![调整后](assets/monitor-after.png) |

窄屏原先留给主机名的宽度不足，右侧关键数值在首屏之外。现在优先显示主机、延迟、下载量，保留原始列映射。上行曲线的末端接近最低值，旧版端点被卡片圆角裁切。新版预留上下与末端空间，关闭默认发光。图中使用固定数据的监控测试视图，完整应用另见[浅色](assets/workbench-light.png)和[深色](assets/workbench-dark.png)。

![图表页](assets/gallery-charts.png)

多序列折线用稀疏标记和图例匹配，降低颜色相近时的识别成本。显示分组柱时按文档恢复柱间空隙与外端圆角。图表页通过 `md3e_charts` 构建标签提供，避免默认 Gallery 超出体积预算。

## 分组件族核查

| 组件族 | 依据和结果 |
|---|---|
| HCT、语义色、排版、Surface、Card | 保留五级表面、强调字体、三档密度和主题桥接。Gallery 普通分区取消统一描边，保留高对比边界。核心主题和状态层由现有对比度矩阵回归。 |
| Button、IconButton、ShapeButton、FAB、分组及工具栏 | 保留尺寸、按压形变和相邻圆角。检查 Actions 页与按钮密度、RTL、ReduceMotion 测试。 |
| Checkbox、Radio、Switch、Chip、Slider、分段选择 | 保留轨道、状态层、选中图标与语义。Inputs 页及纯几何 Golden 未要求更新。 |
| 输入、搜索、表单、组合框、Token、Stepper、内联编辑 | 保留组件变体，紧凑监控样本改用填充搜索槽。查看焦点、禁用、自动完成与边界测试。 |
| 导航、Drawer、Rail、Sidebar、Tabs、Router、桌面外壳 | 保留导航指示器、选中与焦点分工。宽窄屏和 RTL 路由检查覆盖页面切换，未改变上游路由动效。 |
| 浮层、菜单、对话框、提示、Toast、Snackbar、选择器 | 保留浮层色阶与模态语义。复用拾取、取消、焦点归还、退场绘制和动效测试。 |
| 进度、Loading、Ripple、Skeleton、Shape、图标 | 保留现有形变和弹簧定义。核对主题页、形状页、动效页及既有几何、按需链接测试。 |
| 列表、Carousel、树、网格、分页、虚拟表格 | 表格排序下划线按实际表头底色检查，必要时回退 OnSurface，高对比分隔线用 Outline。Workbench 列按窗口分档。其他容器维持原密度。 |
| 折线、微图、指标卡 | 修复主题锚点回退碰撞、端点裁切与重复发光。Elevated 恢复 E1。图例与数值标签不再整体淡化。针对单门课程分布，自动轴在格式化刻度重复时减少刻度数，柱顶数值预留空间。 |
| 柱图、环图、占比条 | 柱图低幅渐变，高对比用实色。环图和占比条在高对比关闭装饰光。占比条间隙不再误选相邻段。 |
| 文档、Markdown、Callout | 暗色中对比 Note、Important、Caution 混色后正文曾为 3.54–3.57。加入混色前置检查，普通提示块移除重复边框。 |
| 编辑器、代码与 Diff | 注释、标点和行号提高到正文目标，保留语法、选区与 Diff 语义。静态测试覆盖两种底色，未穷举所有叠层。 |
| 本地图像、网络图、灯箱、视频、音频 | 加深视频上下遮罩，白色标题不再落在原来快速消失的遮罩上。保留封面取色、缩放和错误态。真实媒体动态背景仍需真机抽查。 |

## 验证范围

- Gallery 按亮色标准、暗色中对比、高对比暗色 RTL 三组，每页取顶部和底部。默认 9 页共 54 张，带图表共 60 张。根包 M19–M22 另有 21 张桌面布局、表单、浮层和数据控件样本。Workbench 另有 16 张，含 520、760、1280 DIP、面板与设置。组件全景覆盖中文，Gallery 覆盖英文。截图不作为字体相关 Golden。
- 色板回归覆盖三种种子、七种变体、两种明暗、三档对比度，共 126 组，每组检查前八位、弱化后的合成对比度和近似碰撞。附加同色 Tertiary 回退用例。微图端点以实际核心像素验证，显式 Glow 开关独立比较。
- 阅读测试覆盖五种提示块的明暗和三档对比度，以及编辑器三种主题变体。复核全仓现有交互、无障碍、时钟、退场和非有限值测试。未改 Windows 或 Linux Golden。
- 根模块 13 个包及独立 m2-demo 无缓存测试通过。默认 Gallery 在 Linux 为 20,768,953 字节，Button 为 14,076,985 字节。带图表页的扩展 Gallery 另做测试与构建，不调整默认预算。
- 本机未运行 Windows、macOS 和浏览器真窗口。交叉编译只验证构建。未对每个组件的所有状态、语言、动态背景和自定义配色逐像素认证。

## 性能复核

基线归档和当前目录依次运行 `go test -run '^$' -bench 'Benchmark(AreaSparklineTick|LineChartLimitedTicks|DashboardChartsSteady|DataTable100K|StackedLayout)$' -benchtime=200ms -count=3 -benchmem . ./charts`。以下为三轮中位数，耗时单位 ns/op。

| 场景 | 基线 | 校准后 | 前后分配次数/op |
|---|---:|---:|---:|
| 10 万行静止 | 178903 | 187467 | 179 |
| 10 万行滚动 | 964859 | 975938 | 252 |
| 占比条布局 | 149.7 | 149.6 | 0 |
| 折线有限刻度 | 653151 | 802684 | 32 |
| 仪表盘静止 | 125526 | 69364 | 10 |
| 微图路径 | 4803 | 6722 | 0 |

折线与微图样本中位耗时上升，仪表盘下降。微图基准只调用未改动的路径构建函数。运行间波动较大，单次对比不能确定改动带来的耗时差异。各项中位分配次数未增加。

## 重现

在仓库根目录运行。截图写入临时目录，关闭导出环境变量时使用测试临时目录。

```sh
export CGO_ENABLED=0
out=$(mktemp -d)
MD3E_EXPORT_BOARD_DIR="$out" go test -count=1 . -run VisualBoard
MD3E_EXPORT_BOARD_DIR="$out" go test -count=1 -tags md3e_charts ./examples/gallery -run TestGalleryVisualMatrix
MD3E_EXPORT_BOARD_DIR="$out" go test -count=1 ./examples/workbench -run Export
go run -tags md3e_charts ./examples/gallery
```
