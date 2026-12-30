# Go 官方上游反馈索引

各语言共用这份索引。Coordinator 收到上游候选后，按源码位置、页面或实际行为查找已有记录，再比较具体问题。原文与影响相同，沿用已有链接。同页有新问题，或示例、组合方式、影响发生变化时，重新核对范围。

审核仍按[上游原文与本地质量责任](WORKFLOW_HANDOFF.md#上游原文与本地质量责任)逐项独立判断。索引只用于查重，不提供评级、修订或发布授权。上游 Issue 的关闭、官方源码修订和项目采用是三件事。采用情况由正式同步结果确认。

## 首页与共享导航

| 位置 | 已反馈内容 | 上游记录与范围 |
| --- | --- | --- |
| `_content/index.md` · 首页插图 | 双翼飞机图片的替代文本描述成了滑板。 | [golang/go#84287](https://github.com/golang/go/issues/84287) 关联 [CL 876801](https://go.dev/cl/876801)，范围限该图片的替代文本。 |
| `_content/index.md` · 模块镜像与校验和数据库 | “Learn more” 指向 `/dl` 的适切性。 | [#84287 的回复](https://github.com/golang/go/issues/84287#issuecomment-7951658957) 解释了下载页也提供服务概述，另提及 `proxy.golang.org`。不据此认定为死链。 |
| `_content/site.tmpl` · 导航 | 移动端社交链接缺少可访问名称，桌面导航重复使用 `dropdown-description` ID，无下拉菜单的链接也引用了下拉提示。 | [golang/go#84287](https://github.com/golang/go/issues/84287) 中的导航反馈与图片修订分开核对。 |

## Tour 路由与键盘操作

| 位置 | 已反馈内容 | 上游记录与范围 |
| --- | --- | --- |
| `/tour/` 下的无效路径 | 不存在的课程路径返回 HTTP 200，可能被搜索引擎收录。 | [golang/go#81482](https://github.com/golang/go/issues/81482) 已关闭。[CL 833824](https://go.dev/cl/833824) 涉及 404 状态码，[CL 834305](https://go.dev/cl/834305) 涉及错误页展示。 |
| `/tour/welcome/1` 等课程页 | 焦点移到页头的主题按钮或标志后，`PageUp` 和 `PageDown` 不再翻页。 | [golang/go#81596](https://github.com/golang/go/issues/81596) 讨论了焦点范围，关联 [CL 844745](https://go.dev/cl/844745)。本地处理另见 [延期事项](DEFERRED_ISSUES.md) 中的 `81596`。 |

## Go local 社区翻译收录

以下记录用于确认 `welcome/2` 申请过的语言和链接范围。收录申请与翻译缺陷分开处理。

| 申请 | 涉及范围 | 上游记录与范围 |
| --- | --- | --- |
| 首批收录 | 简体中文、法语、德语、韩语。 | [golang/go#81336](https://github.com/golang/go/issues/81336) 已关闭，关联 [CL 829864](https://go.dev/cl/829864)。本项目在 [2026-09-11 同步记录](../UPSTREAM.md#2026-09-11-同步记录) 中记载了四个链接的引入。 |
| 新增收录及既有 URL 更新 | 申请新增斯瓦希里语、哈萨克语、波斯语、阿姆哈拉语，同时把首批四个 URL 从 `/tour` 调整为 `/tour/`。 | [golang/go#81958](https://github.com/golang/go/issues/81958) 包含两组请求。核对时分别确认新语言和旧 URL，不以其中一组的进展推断另一组。 |

## Tour 正文、示例与课程目录

下表记录 2026-12-29 汇总的 23 个位置，来自 `20261229-en-GB-tour-surface-full-rereview-001`。编号只用于回查该轮报告。U01–U21 为原报告单列的候选，F01、F02 来自后续对官方[模块数据](https://github.com/golang/website/blob/821928b3a84aa6ec1bfe648cbfe1c27f556515a5/_content/tour/static/js/values.js#L10-L20)和[列表模板](https://github.com/golang/website/blob/821928b3a84aa6ec1bfe648cbfe1c27f556515a5/_content/tour/static/partials/list.html#L8-L16)的核对。保留原报告及其失败结论。

文件路径相对 `golang/website` 的 `_content/tour/`。页面使用项目 Page ID，UI 使用项目 key。以下 5 条 `golang/go` Issue 由本项目维护者提交，4 条 `golang/tour` 链接为历史讨论，相关范围以各条说明为准。

| 源码位置 | 具体问题 | 上游记录 | 首次汇总编号 |
| --- | --- | --- | --- |
| `/tour/list` · `module.basics.description` | Basics 卡片第二段是缺少主句的片段。核对模块描述与列表模板。 | [golang/go#84476](https://github.com/golang/go/issues/84476) | F01 |
| `/tour/list` · `module.using_tour.description` | `mainly:` 引出功能列表，但卡片下只有 Welcome。其余模块与它平级。 | [golang/go#84476](https://github.com/golang/go/issues/84476) | F02 |
| `welcome.article` · 根级副标题 | `including` 前的冒号把短语和主句隔开。 | [golang/go#84476](https://github.com/golang/go/issues/84476) | U21 |
| `welcome.article` · Go offline | 安装说明只列 `GOPATH/bin`，遗漏自定义 `GOBIN` 的情况。 | [golang/go#84479](https://github.com/golang/go/issues/84479) | U01 |
| `basics/3` | 导出名称的条件还涉及声明位置。局部变量名大写不代表导出。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U02 |
| `basics/10` | `short assignment statement` 混淆短变量声明和赋值。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U03 |
| `basics/13` | 显式转换的说明从数值示例扩大到了所有不同类型的赋值。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U04 |
| `basics/14` | 用 `precision` 解释未定类型数值常量的默认类型，未区分常量种类。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U05 |
| `flowcontrol/9` | `switch` 默认行为与显式 `fallthrough` 的区别。历史讨论针对是否扩展教学内容，维护者倾向保持简短。 | [golang/tour#1755](https://github.com/golang/tour/issues/1755) | U06 |
| `flowcontrol/10` | `Switch cases evaluate cases` 重复使用 `cases`，求值主体不清。 | [golang/go#84479](https://github.com/golang/go/issues/84479) | U07 |
| `moretypes/10` | 切片省略上界时的长度容易被理解成底层数组的长度。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U08 |
| `moretypes/15` | `append` 的第一个参数类型 `[]T` 与元素类型 `T` 混淆。 | [golang/go#84477](https://github.com/golang/go/issues/84477) | U09 |
| `methods/3` | 将预声明的 `int` 与其他包定义的类型混为一谈。 | [golang/go#84478](https://github.com/golang/go/issues/84478) | U10 |
| `methods/6` | 指针接收者方法调用的隐式取址说明遗漏可寻址条件。 | [golang/go#84478](https://github.com/golang/go/issues/84478) | U11 |
| `methods/9` | 以方法签名列表概括全部接口，未限定为示例中的基本接口。 | [golang/go#84478](https://github.com/golang/go/issues/84478) | U12 |
| `methods/12` | `in this example.)` 的句号位置。 | [golang/go#84423](https://github.com/golang/go/issues/84423) | U13 |
| `methods/16` | 类型 switch 中 `those values` 的指代应为各 case 指定的类型。 | [golang/tour#1461](https://github.com/golang/tour/issues/1461) | U14 |
| `methods/20` | `Error` 内反复格式化自身引发的无界递归被描述为 `infinite loop`。 | [golang/go#84478](https://github.com/golang/go/issues/84478) | U15 |
| `methods/25` | `image.Rectangle` 前的不定冠词。 | [golang/go#84423](https://github.com/golang/go/issues/84423) | U16 |
| `concurrency/4` | 历史 Issue 涵盖通道关闭后缓冲值仍可读。另有 `second parameter` 指接收的第二个结果，不能据该 Issue 认定此措辞已反馈。 | [golang/tour#1478](https://github.com/golang/tour/issues/1478) | U17 |
| `concurrency/7` | `binary trees` 与后文 `it` 单复数不一致。 | [golang/go#84479](https://github.com/golang/go/issues/84479) | U18 |
| `concurrency/exercise-web-crawler.go` | `Crawl` 注释中的深度说明和 `fakeFetcher` 注释中的冠词。 | [golang/go#84479](https://github.com/golang/go/issues/84479) | U19 |
| `concurrency/mutex-counter.go` | 示例用 `time.Sleep` 后读取计数。固定等待无法保证所有 goroutine 已完成。 | [golang/tour#655](https://github.com/golang/tour/issues/655) | U20 |

## Tour 补充评论

| 页面 | 已反馈内容 | 上游记录 |
| --- | --- | --- |
| `moretypes/8` | 切片共享底层数组时，只有包含被修改元素的切片才能看到相应变化。 | [#84477 的评论](https://github.com/golang/go/issues/84477#issuecomment-8174194407) |
| `methods/12`、`methods/15` | 限定 nil 指针接收者示例的适用范围，区分对具体类型和接口类型的类型断言。 | [#84478 的评论](https://github.com/golang/go/issues/84478#issuecomment-8174204302) |

## Learn 与 Docs

以下路径相对 `golang/website` 的 `_content/doc/`。2026-12-30 由本项目维护者提交 #84520 至 #84523。Gin 教程的并发问题沿用已有讨论。

| 源码位置 | 已反馈内容与范围 | 上游记录 |
| --- | --- | --- |
| `security/decisions.md` · Large images | 65,536 × 65,536 像素、每像素 32 位的图像，未压缩像素占 16 GiB。原文误写为 16 MiB。 | [golang/go#84520](https://github.com/golang/go/issues/84520) |
| `modules/version-numbers.md` | v2 模块的 `module` 指令多写了版本号。伪版本时间戳的年份应为四位。 | [golang/go#84521](https://github.com/golang/go/issues/84521) |
| `tutorial/json.md` · Custom Marshal and Unmarshal | 声明 `v` 后却编码 `s`，另有 `these method` 单复数问题。该反馈未涉及解码时的格式校验。 | [golang/go#84522](https://github.com/golang/go/issues/84522) |
| `database/prepared-statements.md` · AlbumByID | 第二次使用 `err :=` 时没有新变量，应复用已声明的 `err`。 | [golang/go#84523](https://github.com/golang/go/issues/84523) |
| `database/open-handle.md` · Confirming a connection | 示例在调用 `Ping` 前漏查 `sql.Open` 的错误。 | [golang/go#84523](https://github.com/golang/go/issues/84523) |
| `tutorial/web-service-gin.md` | 多个处理函数并发读写共享的 `albums` 切片，缺少同步。该讨论未涉及传递函数值的说明。 | [golang/go#51097](https://github.com/golang/go/issues/51097) |

## 如何复用

- 同一问题再次出现时，核对当前冻结原文、译文和实际组合。在协调交接中引用已有 Issue，保留本轮独立审核证据。
- 同页的项目自有文案单独判断。例如 `basics/14` 的官方正文已有反馈，项目生成的 Course SEO 仍由项目负责修订和复审。
- 新反馈按实际覆盖的范围补入索引。只有部分重叠的，说明未覆盖的部分。官方同步涉及已列位置时，按实际采用的变更更新记录，保留原链接。
