# 顶层结构审查、代码审查与回归台账

基线为 `22bd7f37e817c1e661bd979d56d1f5c5357b3855`。开工时工作区干净，`git fetch --prune` 后本地 `main` 领先 `origin/main` 27 笔。审查以 [RULE.md](../RULE.md)、[AGENTS.md](../AGENTS.md)、[架构规范](architecture.md)、[Phase 3 ADR](phase3-architecture-review.md) 和 [组件规格](md3e-spec.md) 为准。已关闭全部两项 P0 和四项 P1。A07 是剩余的一项 P1。测试环境为 Linux/amd64、Go 1.27.4，根模块与 M2 Demo 均使用仓库锁定的 MyGo 版本。

## 顶层结构审查与优化清单

表中代码位置指向基线，已修项的回归范围见后文。P0 表示阻断门禁或让错误值进入应用，P1 表示架构与隐蔽交互缺陷，P2 表示维护或覆盖缺口。

| 编号 | 优先级 | 位置 | 问题与根因 | 低侵入方案 | 兼容性与 DCE |
| --- | --- | --- | --- | --- | --- |
| A01 | P0 | `toast_test.go:285–306` | 从标题文本边界取样，位移和缩放把不同字形像素带入采样点，测量出现假反弹。 | 选面板内部纯色像素并校验 I 曲线的实际合成值。 | 只改测试，无绘制或链接变化。 |
| A02 | P0 | `numberinput.go:106–168` | 先放大数字再舍入会溢出，步进溢出按 NaN 回退，小于 12 位小数的步长被舍为零。 | 先约束原始值，缩放不再可表示时保留有限值，保留极小步长精度。 | 两控件维持原签名和常用小数步进，无新增导入。 |
| A03 | P1 | `gridview.go:173–176,319–338` | 临时游标下一帧被当作调用方基底，重建交替撤回。只有空集合会清掉无效索引。 | 从原始基底解析有效游标，越界清为 `-1`。 | 保留外部状态、显式游标及覆盖撤回逻辑。网格保持按需链接。 |
| A04 | P1 | `appshell.go:65–90,216–233`、`adaptive.go:74–127`、`form.go:39–115`、`dialog.go:43–189` | 外壳和内容宽度作用域按全局进入顺序弹出，交错构建会撤掉另一窗口。表单和浮层的固定窗口槽会丢弃第 17 个活跃作用域。 | 按 `ui.Services` 撤回最内层作用域，保留祖先状态，浮层所有权移到编排层。 | 原有 Grid 布局核、表单和浮层接口保持，作用域存储按实际并发深度增长，编排按需链接。 |
| A05 | P1 | `media/image_test.go:69–93,127–177` | 假服务器依赖回环端口，第一帧直接读后台计数，之后用真实时间轮询。约束环境无法建监听，调度也会影响断言。 | 在 HTTP transport 边界注入响应，用并发同步等待响应完成，继续用 Tester 虚拟时钟验证淡入。 | 只改测试，保留异步下载、失败重试和缓存路径。 |
| A06 | P1 | `charts/dce_test.go:45`、`codeview/dce_test.go:45`、`docview/dce_test.go:45`、`media/dce_test.go:47`、`symbols/symbols_test.go:296` | 临时消费模块要求 Go 提取本地 Git 状态，受限环境在链接前失败。 | 对临时构建采用根 DCE 已有的无 VCS 标签、离线、独立工作区设置。 | 维持编译方式和符号断言，覆盖范围可在 Code Review 中独立复查。 |
| A07 | P1 | `routerview.go:90–107`，锁定 MyGo 的 `ui/router.go:602–674` | 已开始的路由过场保存在上游私有状态，切换 ReduceMotion 后仍请求动画帧。 | 等待上游提供保留路由历史和页面模型的完成/取消入口。 | 禁止以重建 Router 模拟取消，保留所有权与历史合同。 |
| A08 | P2 | `docs/architecture.md:218`、`docview/callout.go:92–95,213–225`、`docview/codeblock.go:435–438` | 文档声明 `docview` 无可选符号依赖且已覆盖 Outline DCE。真实导入服务 Callout / CodeBlock，已有 DCE 中也只有 Markdown 路径。 | 用独立 Outline 消费者测符号裁剪，补正编译依赖与按需链接说明。 | 保留文档现有图形，验证窄入口仍剪除符号和编辑器重视图。 |
| A09 | P2 | `internal/mdicon/icons.go:172–182` 与 `symbols/actions.go:90,141`、`symbols/media.go:100`、`symbols/editor.go:86` | Refresh、Photo、Pin、Search 的四段路径文本完全相同。两套包的多数同名图标几何不同。 | 保留独立目录，先校验相同几何的真实维护成本。横跨两个目录的路径数据层可独立决策。 | 暂缓，避免为四段文本引入叶子包依赖或改变根控件几何。 |
| A10 | P2 | `datatable.go:405–582,774–1135`、`outlinetable.go:194–229` | 两表已共享视觉容器、列表状态覆盖、列缓存与提交分发，辅助逻辑目前随 DataTable 外观代码放在一处。 | 沿用共享核。后续若扩展表格行为，再按容器、外部状态和列布局自然拆文件。 | 暂缓搬动。共享实现仍保留相同最小入口和测试。 |
| A11 | P2 | `dropzone.go:42–46,100–104` | 两个 M22 入口静默接受多组 Options，偏离 Phase 3 的单 Options 合约。 | 可统一为其他组件的校验，影响当前传入多个 Options 的调用。 | 单独列为契约决策，代码目前取首项。 |
| A12 | P2 | `theme.go:808–819,911–939` | `registerThemeAlias` 重复发布已命中的弱缓存项，两个别名交替注册时每对分配两次。 | 复用两个快缓存槽位中已命中的映射，在注册表锁内发布新映射。 | 保留弱引用清理和作用域身份，复测 DCE 和堆留存。 |
| A13 | P2 | `docs/md3e-spec.md:299–300`、`docview/codeblock.go:136,248–249` | 旧章节将代码卡卡面记录为 High，并把描边写成默认值，和 Phase 3 实现相反。 | 校对卡面、标题槽与可选描边说明。 | 只改文档，现有画面与 DCE 维持。 |

## 依赖与 ADR 复核

- 生产导入图通过 `go list` 核验。根包直接使用上游公开根包与 `ui`，以及本仓 `tokens`、`motion`、`shape`、`internal/mdicon`。底层包无反向依赖，四个扩展包无回流到根包的导入，四个示例只处于应用层。根模块与独立 M2 Demo 共用 MyGo 锁版；M2 Demo 的根模块替换保留为工程约定。
- 全仓源码扫描未发现包级 `init()` 组件表、包级 `sync.OnceValue` 强引用或上游 internal import。根包最小 Button、Gallery、扩展窄入口和单符号的 DCE 分别有真实编译测试。
- `surface.go` 保持 tonal、阴影、反射和高对比边界决策；`choreography.go` 汇集过场和浮层所有权；`ripple.go` 及 `paintRamp` 负责局部绘制。保留尺寸形变和长按等确实需要参与交互状态的构建期读取。DataTable/OutlineTable 复用表核，SearchField/SearchBar 复用搜索编辑逻辑，Select/Combobox/Autocomplete 继续各自持有不同的值和草稿合约。
- ADR-01/02 由单 Grid 外壳、即时导航宽度和稳定导航 ID 测试验收。ADR-03/04 由 TabStrip 文档切换、独立历史、过缓存限额与 Workbench 流程测试覆盖。ADR-05 涵盖嵌套 Escape、关闭同帧回收、触发器焦点。ADR-06 由 `tokens` 和根包的高对比 / SurfaceStyle 矩阵覆盖。ADR-07 现有 L1–L5 关键帧矩阵通过，A07 仍待上游。ADR-08 由输入 Base、FormField、草稿提交与错误还原测试验证。ADR-09 通过 DCE，ADR-10 通过旧消费者夹具与独立模块校验，`SplitButton` 仍返回三个 Element 和一个 `*bool`。

## 深度审查与闭环台账

| 优先级 | 编号 | 复现与根因链路 | 提交 | 回归证据 |
| --- | --- | --- | --- | --- |
| P0 | A01 | 在 RTL/LTR 切换和物理锚点切换后触发 Restore，旧测试四次都在 97.5 ms 报采样值从 0.053 升到 0.303。面板上缘移动时，采样点穿过文字。 | `8145c03` | `TestToastStackCornersRTLReduceMotionExitAndPostSnackbar` 校验 130 ms 的五个时刻，误差上限 2 个 8-bit 码值，继承动作提交和零待发帧断言。 |
| P0 | A02 | 用 `[1e308, MaxFloat64]`、步长 `0.1`、初值 NaN 构建后，值和 A11y Now 均为 `+Inf`。大值向上步进溢出会跳到最小值，小步长 `1e-15` 不移动。 | `b79f9da` | `TestNumberInputFiniteRangeAtExtremeMagnitudes`、`TestStepperSaturatesOverflowAndSupportsSmallSteps`，覆盖回调、A11y 数值、双向饱和、精细步长及常规十进制端点。 |
| P1 | A03 | 外部空 `GridState` 配 OnSubmit，第二次稳态构建丢失隐式游标。100K 网格从选中 10 缩至 3 项时仍保留 10。 | `ac1196c` | `TestGridViewExternalStateImplicitCursorSurvivesRebuild`、`TestGridViewVirtualizationSelectionAndShrink`，覆盖点击、方向键、Enter、A11y、覆盖撤回和零待发帧。 |
| P1 | A04 | 第二窗口作用域在第一窗口导航回调内加入，900 DIP 窗把首帧内容宽度错报为 900 DIP，随后误撤第二窗口。表单/浮层的第 17 个作用域无法继承错误、退出或祖先所有权。 | `ed42cf9` | `TestAppShellScopesStayWithTheirWindowAcrossOverlappingBuilds`、`TestFormAndOverlayScopesSurviveSixteenOtherWindows`，以及现有 RTL、窄宽换档、强制父退场与分层 Escape。 |
| P1 | A05 | 受限环境执行原测试，在 `httptest.NewServer` 监听时失败。第一帧也缺少请求完成的同步条件。 | `8bdd446` | `TestNetImageLoadFadeRetryAndEmpty` 在沙箱内连续 10 次通过。检查请求数量 2→3、空 URL、加载占位、500 后重试、淡入待发帧和稳态。 |
| P1 | A06 | 临时消费模块在 sandbox 及一次沙箱外全量运行中报 `error obtaining VCS status: exit status 128`，尚未进入链接符号检查。 | `818fb0b` | 各扩展包的 `TestZeroBloatDeadCodeElimination` 和 `symbols.TestDeadCodeElimination` 使用确定的临时模块环境，在常规沙箱内通过。 |
| P1 | A07 | 在 `TransitionMatch` 开始后挂起 100 ms，开启主题 ReduceMotion。单用 `TransitionNone` 与加整窗 `DisableAnimations()` 两种路径均留下 `FramePending=true`，当前路由仍为 `/details`。 | 等待上游 | 见下文复现。现有新导航在 ReduceMotion 下零待发帧测试继续通过。 |
| P2 | A08 | 导入图与 README 箭头及架构 §2 不一致，独立 Outline 入口原先只有文档声明。 | `818fb0b` | 临时 Outline 消费者断言自己确实链接调用，同时检查两个重编辑器入口、符号目录、图表和媒体均被裁剪。 |
| P2 | A09–A11 | 相同图标数据和大型私有辅助文件属于维护开销。DropZone 多 Options 行为需要兼容性决策。 | 暂缓 | 具体位置和处理边界见结构清单。 |
| P2 | A12 | 复用暖态主题弱缓存条目，并在注册表锁内发布以维持映射一致性。 | 主题缓存续审提交 | `TestThemeAliasWarmRegistrationAndRebind` 从每对两次分配降到零，并验证别名重新绑定。 |
| P2 | A13 | 按 CodeBlock 默认值和对比度回归同步低色阶表面说明。 | 随本审查记录提交 | `TestCodeBlockBorderlessDefaultHairlineOptInAndHighContrast`。 |

## RouterView 上游阻塞复现

使用锁定版本，在根目录把以下程序保存至仓库外，再执行 `CGO_ENABLED=0 go run /tmp/router-mid-motion.go`。两种策略都打印 `true true /details`。第一个布尔值表示切换前有待发帧，第二个表示切换后仍有待发帧。上游 `Router.build` 只有 `leaving` 通道完成时才清除旧页，`TransitionNone` 与帧内瞬时标记只影响开始新过场的分支。清除已运行过场需要上游公开入口，或者由上游在 `TransitionNone` 下就地结束旧通道。两种改动都应保留 Router、历史和页面模型。

```go
package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/imicola/mygo-md3e"
)

func main() {
	for _, disableAnimations := range []bool{false, true} {
		router := ui.NewRouter("/home")
		router.Transition = ui.TransitionMatch
		router.Animation = &ui.Animation{Duration: 2 * time.Second}
		theme := md3e.ThemeFromSeed(md3e.DefaultSeedColor)
		tt := ui.NewTester(func(c *ui.Context) {
			if disableAnimations && theme.ReduceMotion {
				c.DisableAnimations()
			}
			md3e.ThemeScope(c, theme, func() {
				md3e.RouterView(c, router, func(route *ui.Route) {
					ui.Text(c, route.Path())
				}).Fill()
			}).Fill()
		}, 420, 240)
		tt.Frame()
		router.Push("/details")
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		before := tt.FramePending()
		theme = md3e.ThemeFromSeed(md3e.DefaultSeedColor, md3e.ThemeOptions{ReduceMotion: true})
		tt.Frame()
		fmt.Println(before, tt.FramePending(), router.Location())
	}
}
```

## 验证记录

基线编译、两个 vet 与独立 M2 Demo 的三项检查通过。全量基线出现 Toast 退场像素断言、DCE 临时模块 VCS 和媒体测试回环监听失败。终验以直接运行的命令、构建产物和退出码为准。

以下根模块命令已逐条执行。桌面构建与本机检验设置 `CGO_ENABLED=0`，使用独立 Go 构建缓存目录。

| 命令 | 实测 |
| --- | --- |
| `CGO_ENABLED=0 go build ./...` | PASS |
| `CGO_ENABLED=0 go vet ./...` | PASS |
| `go tool mygo vet` | PASS |
| `CGO_ENABLED=0 go test -count=1 ./...` | PASS，13 个包含 DCE、Golden、对比度、关键帧和三个主模块示例 |
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` | PASS |
| `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./...` | PASS |
| `GOOS=js GOARCH=wasm go build ./...` | PASS |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` | PASS，补充交叉编译 |
| `CGO_ENABLED=0 go build -o /dev/null ./examples/gallery` | PASS |
| `CGO_ENABLED=0 go build -o /dev/null ./examples/workbench` | PASS |
| `CGO_ENABLED=0 go build -o /dev/null ./examples/desktop-demo` | PASS |
| `git diff --check` | PASS |

### 独立 M2 Demo

| 在 `examples/m2-demo` 执行 | 实测 |
| --- | --- |
| `CGO_ENABLED=0 go vet ./...` | PASS |
| `go tool mygo vet` | PASS |
| `CGO_ENABLED=0 go test -count=1 ./...` | PASS |

### 二轮差异复核

以 `git diff 22bd7f3..HEAD` 检查导入和公开定义。未改 Go 模块锁版、组件公开签名、颜色角色、预设弹簧或 Golden 文件。保留了现有焦点 Handle、外部指针、主题和状态所有权。唯一已确认且未关闭的高优先级项为 A07。跨平台构建证据覆盖编译，相关平台的原生窗口事件未在本机实测。

### 性能、DCE 与堆留存

使用 `-benchmem -benchtime=250ms -count=3`。下表为首轮基线与首轮修复后的三轮中位数。稳态分配相同，短窗口时延和滚动字节数存在轮间波动，不能由此归因给某一提交。

| 场景 | 基线 | 本轮复测 |
| --- | --- | --- |
| DashboardSteady | 171.5 µs，2,904 B，95 allocs/op | 180.7 µs，2,904 B，95 allocs/op |
| DataTable100K/Steady | 327.0 µs，4,408 B，180 allocs/op | 334.9 µs，4,408 B，180 allocs/op |
| DataTable100K/Scroll | 897.4 µs，7,550 B，255 allocs/op | 1,022.8 µs，7,550 B，255 allocs/op |
| GridView100K/Steady | 314.5 µs，3,080 B，96 allocs/op | 318.6 µs，3,080 B，96 allocs/op |
| GridView100K/Scroll | 686.5 µs，10,514 B，295 allocs/op | 632.9 µs，10,085 B，295 allocs/op |
| OutlineTable/Steady | 365.8 µs，6,672 B，297 allocs/op | 384.5 µs，6,672 B，297 allocs/op |
| OutlineTable/Scroll | 1,181.5 µs，28,191 B，408 allocs/op | 965.8 µs，28,345 B，408 allocs/op |
| ShapeMorphDraw/Steady | 24.6 µs，0 B，0 allocs/op | 24.2 µs，0 B，0 allocs/op |
| ShapeMorphDraw/Animated | 37.9 µs，36 B，1 alloc/op | 37.9 µs，36 B，1 alloc/op |
| StackedLayout | 142.6 ns，0 B，0 allocs/op | 148.3 ns，0 B，0 allocs/op |
| LineChartLimitedTicks | 1,390.1 µs，1,424 B，32 allocs/op | 1,441.2 µs，1,426 B，32 allocs/op |
| DashboardChartsSteady | 127.2 µs，448 B，10 allocs/op | 127.4 µs，448 B，10 allocs/op |
| SparklineTick | 3,261.8 µs，1,530 B，18 allocs/op | 3,134.3 µs，1,530 B，18 allocs/op |
| MonitorSliceSteady | 本轮未测基线 | 952.9 µs，8,624 B，318 allocs/op |

- 最小 Button 为 14,065,656 B，预算 14,100,000 B。Gallery 为 20,695,032 B，预算 21,000,000 B。符号禁表通过。
- Dashboard 的暖态 Go 堆增量为 643,032 B。主题 churn 留存增量为 83,712 B，两组弱引用计数均从 0 回到 0。
- `TestShapeMorphDrawAllocations` 与 `TestWarmedDrawZeroAllocations` 均通过。

A12 续审使用同样的基准参数，以 `6c5ab18` 为比较基线。下表是分配实测中位数。

| 稳态场景 | A12 前 | A12 后 |
| --- | --- | --- |
| DashboardSteady | 2,904 B/op，95 allocs/op | 2,904 B/op，95 allocs/op |
| DataTable100K | 4,408 B/op，180 allocs/op | 4,392 B/op，179 allocs/op |
| GridView100K | 3,080 B/op，96 allocs/op | 3,064 B/op，95 allocs/op |
| OutlineTable | 6,672 B/op，297 allocs/op | 6,656 B/op，296 allocs/op |

A12 后最小 Button 为 14,064,336 B，Gallery 为 20,679,152 B。DCE 符号禁表和尺寸门槛通过。Dashboard 暖态 Go 堆增量为 642,840 B，主题 churn 留存增量为 149,224 B，两组弱引用计数均从 0 回到 0。
