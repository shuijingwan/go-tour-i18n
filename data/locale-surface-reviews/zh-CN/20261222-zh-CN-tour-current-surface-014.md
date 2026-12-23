# Locale Surface Review Evidence: zh-CN

## Mechanical identity

- locale: `zh-CN`
- review-id: `20261222-zh-CN-tour-current-surface-014`
- reviewer: `chatgpt-work-zh-CN-extra-high-full-rereview-20261221-001`
- date: `2026-12-22`
- reviewer bundle SHA-256: `ff2f07fac2424e8f022460baf594ed2b8a65cd5fb19e02e461421f01eaed7e28`
- review package SHA-256: `c321fab82d7601dd687940fedff81978cfcfa210470de0910e6e182cfb5448dc`
- coverage: pages=103, ui=118, articles=7, translation_units=122, other_surfaces=22
- production state at scaffold time: `live`
- public identity: `https://go-dev.shuijingwanwq.com/` (`go-dev.shuijingwanwq.com`)

## Reviewer conclusions

- language quality review result: `failed`
- findings: 8（语言资产 6 项，组合源码 2 项）
- preview acceptance result: `NOT RUN`

## 审核身份与依据

- 本轮模型为 GPT-6.2，推理级别为 Extra High。续用维护者在同一独立 Reviewer 会话已核对的 Work 配置，本次请求指定同一模型与推理级别。
- 完整独立 Surface 复评，按冻结材料逐项比较，不采用历史 Surface 评级或增量豁免。
- 维护者交接指定 Tour finalization 为 `qc-018`，SHA-256 为 `cf8fe08e2eb304c38ced5c4686cfd3c58b4e6271898910b2751dda5dc95db2f8`。该 SHA-256 是交接引用。用原 Reviewer Bundle 所含 `qc-018` Snapshot manifest 复核了全部 122 个组合 TU。
- 工作树身份以此次 Reviewer ZIP、package SHA-256 及冻结 source SHA-256 为准。本次附件未附独立 Git commit 或 Preview release identity。
- 术语表 `locales/zh-CN/glossary.yaml`，SHA-256 `8274adcbf02829356d814a6bed6b77bf9e4508d850c0eed7efabd1fcbecbe54c`。
- 英文 UI `internal/tour/ui/en.json` SHA-256 `043e10aa707ddf51693649a9850d4e8bd6aa922ff1d6d69a9acce94cc7169548`，中文 UI `internal/tour/ui/zh-CN.json` SHA-256 `7bdebf6fe2f14dcd337b104bf72f6945d286b15ca94fc8bd0b67a7ec39fb5bcd`。
- `locales/zh-CN/article-metadata.json` SHA-256 `b35eec52636238836fb9d904dbf03a627a2ccd95dc4279567e13001f32b836a6`。
- `locales/zh-CN/course-metadata.json` SHA-256 `ab617abc28dc08460669a7941a3e99b2fd4d9d6da81619c4a716727d91ed6266`，schema v1。
- 原 scaffold SHA-256 `61058912a190c62cfc8a8315576a1bde6ee79170a44b9166d5a01adbb22c054d`。
- 实读 Bundle Locale Surface Review 的 Stage A、evidence、缺陷回流和 Stage B 边界，Course SEO 的 schema v1 条款，以及相关术语、语言提示、handoff 和 TU 边界条款。附件身份在本会话核验，维护者终端承担仓库实时 CURRENT 检查。

## 完整覆盖

| 资产 | 已复核 | 审核边界 |
| --- | ---: | --- |
| Page | 103/103 | 页标题、稳定 ID 与实际路由、正文和配套导航、示例及 SEO 的组合。 |
| UI | 118/118 | 逐 key 对照 source/target、plain/rich、术语、占位符与实际消费。 |
| Article metadata | 7/7 | 各 article 根级标题、副标题及列表/课程标题组合。 |
| Course SEO | 103/103 | 每页完整英文和中文上下文、route 与 schema v1 description。 |
| Other surfaces | 22/22 | registry、shell、项目、SEO、第一方运行时、模板与 partial。 |
| TU 组合上下文 | 122/122 | 103 Page 与 19 Example，沿用 qc-018 的语言资格。 |

122 个 source 与 qc-018 Snapshot 一致。39 个 Page 候选和 19 个 Example 候选字节完全匹配。另有 64 个 Page 仅文件末尾 LF 数量不同，按其冻结候选核对后正文逐字节一致。Course SEO 始终使用 package 内当前 canonical target 及其 SHA-256。未执行新 TU QC。

逐项检查 264 条机器提示，提示内容为保留的代码身份、语言自名或惯用技术词。实际模板和 JS 消费键均可定位到 catalog。transport 参考清单里的 `execution.error` 与 `execution.running` 在冻结源码中没有实际调用，仅属于辅助引用。活动编译、格式化和运行出口按实际消费逻辑复核。

## Findings

### F01 · Course SEO · flowcontrol/8

位置为 `locales/zh-CN/course-metadata.json` 中 `flowcontrol/8` 的 `description`，公开路径为 `/tour/flowcontrol/8`。

问题在「并比较停止条件、初始值与标准库结果」。这个并列项将循环停止条件、试验初值和计算结果放在同一个比较关系里。正文实际要求修改停止条件后观察迭代次数、尝试其他初值、再将函数结果与标准库 `math.Sqrt` 的结果对照。修订范围为该 description 的练习动作及比较对象，保留原有牛顿法和平方根主题。

### F02 · Course SEO · methods/3

位置为 `locales/zh-CN/course-metadata.json` 中 `methods/3` 的 `description`，公开路径为 `/tour/methods/3`。

「不能来自其他包或内置类型」让「来自」同时支配包和类型，容易把内置类型作为底层类型也读成禁止条件。正文的要求是接收者类型须在声明该方法的包中定义，包内也不能为 `int` 等内置类型声明方法。页内恰用新定义的数值类型 `MyFloat` 示范合法做法。修订范围为该 description 的接收者定义归属与内置类型限制。

### F03 · Course SEO · methods/16

位置为 `locales/zh-CN/course-metadata.json` 中 `methods/16` 的 `description`，公开路径为 `/tour/methods/16`。

「类型选择如何连续执行多个类型断言」将教学类比具体化为一串实际执行的断言。原文的例子用 `i.(type)` 匹配分支中列出的类型，并随匹配分支确定变量 `v` 的类型和值。修订范围为该 description 开头对机制的说明，保留「类型选择」及分支变量的教学重点。

### F04 · Course SEO · concurrency/1

位置为 `locales/zh-CN/course-metadata.json` 中 `concurrency/1` 的 `description`，公开路径为 `/tour/concurrency/1`。

「go 语句的求值与执行发生在哪个 goroutine」把求值和执行都归到 `go` 语句。正文明确区分两件事。`f` 与实参在当前 goroutine 求值，`f` 在新的 goroutine 执行。修订范围为该 description 对这两个事件的指代。

### F05 · UI · tour.list_description

位置为 `internal/tour/ui/zh-CN.json` 的 `tour.list_description`，消费处为 `/tour/list` 的文档描述，包含 `internal/tour/tour.go` 和 `_content/tour/static/js/services.js` 的列表路径。

「浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。」的冒号把后一分句接在「模块和课程」之后，产生将被浏览的多项内容释为一门课程的歧义。英文中交互式入门指的是 Go 语言之旅本身。修订范围为该 key 的两层指代，保留品牌和目录用途。

### F06 · UI · site.intro

位置为 `internal/tour/ui/zh-CN.json` 的 `site.intro`，由 `_content/tour/template/home.tmpl` 在首页正文与 meta description 同时消费。

「当前首先提供简体中文，后续可自然扩展至其他语言」把英文的首个可用语言与可扩展性写成当前供给与未来供给的对比。当前冻结 registry 在同一个首页已展示简体中文和其他语言入口，与这种时间表述不一致。修订范围限该 key 描述的交付顺序和项目扩展能力。其他入口是否在线属于独立渲染和部署验收。

### S01 · 组合源码 · 旧锚点落点与课程主题错配

`_content/tour/static/js/app.js` 的 `$locationChangeStart` 仍消费 `_content/tour/static/js/values.js` 的旧锚点映射。冻结课程目录可以复核实际落点。旧 `#33` 标注 Making slices，当前跳转到切片字面量。旧 `#72` 标注 Web Crawler，当前跳转到互斥锁。旧 `#73` 标注后续资源，当前跳转到 Web 爬虫。

同类检查覆盖 `values.js` 第 88–162 行有明确导向的映射。标注主题与当前目标标题不同的索引为 `#32–#45`、`#52–#61`、`#72–#73`。其中旧主题是否有等价现行页须按历史锚点合同处理。此项是冻结源码相对于当前 Page 目录的组合发现，属于旧链接导航路径。

### S02 · 组合源码 · 点击控件缺少键盘交互语义

`_content/tour/template/index.tmpl` 第 76–77 行的目录和反馈入口是带指令的 `div`。两份 partial 只把本地化 `title` 放在内层 `span`，`_content/tour/static/js/directives.js` 的对应指令仅为外层注册 `click`。目录列表 `toc.html` 第 7 行的课程展开同样通过 `span` 的点击行为绑定。源码中这些入口缺少可聚焦、可由键盘激活的交互语义，目录标题和 GitHub Issues 文案本身与目的地相符。

同类的编辑器实例位于 `editor.html` 第 22–24、43–46 行，文件选择、两个开关和四个工具动作用无 `href` 的锚元素绑定点击。CodeMirror 已有 Run/Format 快捷键，但这些快捷键未赋予控件本身可访问性。此项仅记录源码事实，供正常渲染验收覆盖相应控件。

## Page 与 Course SEO 逐项记录

| 索引 | Page ID | 公开路由 | 组合与 SEO 复评 |
| ---: | --- | --- | --- |
| 1 | `welcome/1` | `/tour/welcome/1` | 教程操作摘要覆盖目录、翻页、运行、编辑、格式化与高亮，按钮名称与编辑器对应。 |
| 2 | `welcome/2` | `/tour/welcome/2` | 语种名单和进入下一页的动作对应，语言自名保留，链接与目录身份区分。 |
| 3 | `welcome/4` | `/tour/welcome/3` | 本机安装、独立运行与在线选项一致，对应实际路由 /tour/welcome/3。 |
| 4 | `welcome/5` | `/tour/welcome/4` | 沙箱、固定起始时间和确定性输出与修订正文一致，资源限制在原文范围内。 |
| 5 | `welcome/3` | `/tour/welcome/5` | 保留第一个模块已经完成及两个后续入口，对应实际路由 /tour/welcome/5。 |
| 6 | `basics/1` | `/tour/basics/1` | 包组成、main 入口和导入路径末项命名惯例与正文和编程示例对应。 |
| 7 | `basics/2` | `/tour/basics/2` | 括号内分组与多个导入语句的对照准确，保持原文代码风格建议。 |
| 8 | `basics/3` | `/tour/basics/3` | 大写导出规则和由 pi 到 Pi 的示例动作指向包外访问，未调换标识符。 |
| 9 | `basics/4` | `/tour/basics/4` | 函数参数数目和 add 的类型位置对应当前示例。 |
| 10 | `basics/5` | `/tour/basics/5` | 省略类型须满足连续、具名和同类型三个条件，末项保留类型。 |
| 11 | `basics/6` | `/tour/basics/6` | swap 的两个字符串与可有多个返回值的教学重点一致。 |
| 12 | `basics/7` | `/tour/basics/7` | 命名返回值及裸返回在短函数中适用的建议均对应。 |
| 13 | `basics/8` | `/tour/basics/8` | var、类型位置以及包级和函数级两种位置准确。 |
| 14 | `basics/9` | `/tour/basics/9` | 逐变量初始值和省略显式类型的条件、推断关系对应。 |
| 15 | `basics/10` | `/tour/basics/10` | 以函数内部及隐式类型 var 为对照，函数外限制完整。 |
| 16 | `basics/11` | `/tour/basics/11` | 基本类型概览、声明分组和整数类型选用建议在正文范围内。 |
| 17 | `basics/12` | `/tour/basics/12` | 无显式初始值的条件及三个零值类别准确对应。 |
| 18 | `basics/13` | `/tour/basics/13` | 以目标类型表达式和异类型数值赋值场景概括本页。 |
| 19 | `basics/14` | `/tour/basics/14` | 准确区分有类型值与无类型数值常量的推断场景。 |
| 20 | `basics/15` | `/tour/basics/15` | const 常量种类以及短变量声明不适用的说明对应。 |
| 21 | `basics/16` | `/tour/basics/16` | 高精度、无类型常量的上下文类型及 int 的位宽限制对应。 |
| 22 | `basics/17` | `/tour/basics/17` | 课时完成、返回模块列表或进入下一课均对应实际教学用途。 |
| 23 | `flowcontrol/1` | `/tour/flowcontrol/1` | for 的三个部件、作用域、停止条件和括号规则对应。 |
| 24 | `flowcontrol/2` | `/tour/flowcontrol/2` | 仅概述初始化语句和后置语句可省略，两项均保留。 |
| 25 | `flowcontrol/3` | `/tour/flowcontrol/3` | 与前页和本页连续，省略初始化与后置语句时可省分号，并对应 C 的 while。 |
| 26 | `flowcontrol/4` | `/tour/flowcontrol/4` | 省略循环条件可表达无限循环，摘要与标题、示例一致。 |
| 27 | `flowcontrol/5` | `/tour/flowcontrol/5` | if 与 for 的类比、表达式可省括号和必须用大括号准确。 |
| 28 | `flowcontrol/6` | `/tour/flowcontrol/6` | if 短语句先执行及其变量在整条 if 语句内的作用域准确。 |
| 29 | `flowcontrol/7` | `/tour/flowcontrol/7` | else 可访问及两个 pow 调用的范例目标对应。 |
| 30 | `flowcontrol/8` | `/tour/flowcontrol/8` | 牛顿法计算平方根与正文相符。摘要合并了三个实际不同的练习动作，见 F01。 |
| 31 | `flowcontrol/9` | `/tour/flowcontrol/9` | 当前描述与修订后的 case 匹配表达式、首个分支及正常结束行为一致。 |
| 32 | `flowcontrol/10` | `/tour/flowcontrol/10` | 由上至下的匹配表达式求值顺序及 i 等于 0 的例子与修订正文一致。 |
| 33 | `flowcontrol/11` | `/tour/flowcontrol/11` | 无条件 switch 与 switch true 的等价关系及长条件链用途准确。 |
| 34 | `flowcontrol/12` | `/tour/flowcontrol/12` | 参数立即求值，延迟调用在外层函数返回时执行，两者清晰。 |
| 35 | `flowcontrol/13` | `/tour/flowcontrol/13` | 延迟调用入栈及后进先出执行与示例对应。 |
| 36 | `flowcontrol/14` | `/tour/flowcontrol/14` | 结束页保留课程导航语义。 |
| 37 | `moretypes/1` | `/tour/moretypes/1` | 内存地址、指针类型和零值，以及取址和间接访问的重点齐全。 |
| 38 | `moretypes/2` | `/tour/moretypes/2` | struct 字段集合及简短 .play 示例的关系一致。 |
| 39 | `moretypes/3` | `/tour/moretypes/3` | 点号选择和访问字段对应本页和示例。 |
| 40 | `moretypes/4` | `/tour/moretypes/4` | 指针字段选择及省略显式解引用的写法准确。 |
| 41 | `moretypes/5` | `/tour/moretypes/5` | 具名字段、部分字段和顺序规则以及取指针均来自正文。 |
| 42 | `moretypes/6` | `/tour/moretypes/6` | 长度和元素类型、长度属于类型、不能调整大小彼此一致。 |
| 43 | `moretypes/7` | `/tour/moretypes/7` | 数组上的切片视图及半开区间规则准确。 |
| 44 | `moretypes/8` | `/tour/moretypes/8` | 底层数组承载数据，修改及共享的关系保留。 |
| 45 | `moretypes/9` | `/tour/moretypes/9` | 未写长度的切片字面量与后备数组关系对应。 |
| 46 | `moretypes/10` | `/tour/moretypes/10` | 明确上界取当前被切片对象的长度，与修订正文及四个表达式一致。 |
| 47 | `moretypes/11` | `/tour/moretypes/11` | 长度、容量及重新切片的前提与实际例子对应。 |
| 48 | `moretypes/12` | `/tour/moretypes/12` | nil 切片的长度、容量及底层数组三项性质准确。 |
| 49 | `moretypes/13` | `/tour/moretypes/13` | make 的零值数组、引用关系和容量参数对应。 |
| 50 | `moretypes/14` | `/tour/moretypes/14` | 其他切片可作为切片元素，二维结构在本页示例中可见。 |
| 51 | `moretypes/15` | `/tour/moretypes/15` | 追加值、底层数组容量不足和返回切片的关系正确。 |
| 52 | `moretypes/16` | `/tour/moretypes/16` | 切片与映射的适用范围，切片的索引和元素副本准确。 |
| 53 | `moretypes/17` | `/tour/moretypes/17` | 忽略索引或值，以及仅索引时省略第二个变量，两项对应。 |
| 54 | `moretypes/18` | `/tour/moretypes/18` | Pic、二维切片、8 位无符号数和生成图像的练习一致。 |
| 55 | `moretypes/19` | `/tour/moretypes/19` | 映射键值关系、nil 限制和 make 已初始化映射均准确。 |
| 56 | `moretypes/20` | `/tour/moretypes/20` | 映射字面量须写键，与结构体字面量的类比对应。 |
| 57 | `moretypes/21` | `/tour/moretypes/21` | 省略重复的字面量内类型写法与该页条件一致。 |
| 58 | `moretypes/22` | `/tour/moretypes/22` | 四种映射操作、两值赋值和缺键零值与正文和示例一致。 |
| 59 | `moretypes/23` | `/tour/moretypes/23` | WordCount 的词频映射和提供的测试目标准确。 |
| 60 | `moretypes/24` | `/tour/moretypes/24` | 函数可传递、可作参数和返回值，描述贴合本页。 |
| 61 | `moretypes/25` | `/tour/moretypes/25` | 外部变量引用、访问和修改准确，各自的 sum 明确限定于 adder 示例。 |
| 62 | `moretypes/26` | `/tour/moretypes/26` | fibonacci 返回闭包且闭包依次产生斐波那契数，练习目标明确。 |
| 63 | `moretypes/27` | `/tour/moretypes/27` | 课程结束和下一步导航均对应。 |
| 64 | `methods/1` | `/tour/methods/1` | 独立接收者参数位置及为类型定义方法的说明对应。 |
| 65 | `methods/2` | `/tour/methods/2` | Abs 的方法和普通函数对照与相邻课程及本页示例主题一致。 |
| 66 | `methods/3` | `/tour/methods/3` | 非结构体方法的教学目标正确，但摘要把内置类型并入「来自」的对象，见 F02。 |
| 67 | `methods/4` | `/tour/methods/4` | 指针接收者修改所指值与值接收者操作副本的对照准确。 |
| 68 | `methods/5` | `/tour/methods/5` | Abs、Scale 改写为函数及删除指针标记的练习对应。 |
| 69 | `methods/6` | `/tour/methods/6` | 指针参数和调用指针接收者方法时的隐式取址关系准确。 |
| 70 | `methods/7` | `/tour/methods/7` | 值参数与隐式解引用的反向类比对应。 |
| 71 | `methods/8` | `/tour/methods/8` | 修改所指值与避免复制两项理由齐全，统一接收者形式仍为建议。 |
| 72 | `methods/9` | `/tour/methods/9` | 接口签名、实现关系及 Vertex 示例错误对应。 |
| 73 | `methods/10` | `/tour/methods/10` | 隐式实现与跨包解耦准确，implements 是对比用的关键词名称。 |
| 74 | `methods/11` | `/tour/methods/11` | 接口值的值和具体类型，以及调用的方法分派准确。 |
| 75 | `methods/12` | `/tour/methods/12` | nil 接收者条件及接口值本身非 nil 的区分，与修订正文一致。 |
| 76 | `methods/13` | `/tour/methods/13` | 无具体类型的方法分派失败及运行时错误对应。 |
| 77 | `methods/14` | `/tour/methods/14` | 空接口、any 别名及 fmt.Print 实参示例准确。 |
| 78 | `methods/15` | `/tour/methods/15` | 单值类型断言的 panic 和双值判断两种情形准确。 |
| 79 | `methods/16` | `/tour/methods/16` | 类型分派和分支变量与例子对应，但摘要把教学类比写成实际执行过程，见 F03。 |
| 80 | `methods/17` | `/tour/methods/17` | Stringer 的定义及打印时按接口采用字符串表示的场景对应。 |
| 81 | `methods/18` | `/tour/methods/18` | IPAddr 实现 fmt.Stringer 和点分四段的练习目标对应。 |
| 82 | `methods/19` | `/tour/methods/19` | fmt 检查两种接口的相似性及 error 的 nil 判断，与修订后括注一致。 |
| 83 | `methods/20` | `/tour/methods/20` | Sqrt 的负数错误值、ErrNegativeSqrt 及原文关于 Error 调用的提醒对应。 |
| 84 | `methods/21` | `/tour/methods/21` | io.Reader、Read、EOF、加解密组件和每次读取 8 字节，与修订正文一致。 |
| 85 | `methods/22` | `/tour/methods/22` | 生成无限 ASCII A 数据流是实际练习目标。 |
| 86 | `methods/23` | `/tour/methods/23` | 包装 Reader、Read 方法和 rot13 变换对应练习。 |
| 87 | `methods/24` | `/tour/methods/24` | Bounds 的返回类型和包限定名与修订正文相符，颜色类型和方法匹配。 |
| 88 | `methods/25` | `/tour/methods/25` | 定义 Image、实现三个方法和展示图像，练习输出准确。 |
| 89 | `methods/26` | `/tour/methods/26` | 仅概述本课完成及后续两种导航路径。 |
| 90 | `generics/1` | `/tour/generics/1` | 类型参数 T 为切片元素类型，comparable 和同类型查找均与修订正文相符。 |
| 91 | `generics/2` | `/tour/generics/2` | 泛型单链表的参数化及补充功能练习对应。 |
| 92 | `generics/3` | `/tour/generics/3` | 泛型结束页的模块目录和下一课功能准确。 |
| 93 | `concurrency/1` | `/tour/concurrency/1` | 已涵盖 goroutine 与同步，但摘要混同 go 语句与被调用函数的执行主体，见 F04。 |
| 94 | `concurrency/2` | `/tour/concurrency/2` | 通道方向与默认阻塞实现同步，对应本页代码与说明。 |
| 95 | `concurrency/3` | `/tour/concurrency/3` | make 容量、缓冲区满和空的阻塞规则对应。 |
| 96 | `concurrency/4` | `/tour/concurrency/4` | 发送方关闭、接收检测、range 和错误用法的原文范围对应。 |
| 97 | `concurrency/5` | `/tour/concurrency/5` | select 等待多项通信、多项就绪时随机选择，与本页机制一致。 |
| 98 | `concurrency/6` | `/tour/concurrency/6` | default 的就绪条件和非阻塞尝试范围对应。 |
| 99 | `concurrency/7` | `/tour/concurrency/7` | 不同树形和相同值序列、Tree 类型及练习目标准确，能与图像替代信息衔接。 |
| 100 | `concurrency/8` | `/tour/concurrency/8` | Walk 和 Same 两步实现目标以及发送、测试语义对应。 |
| 101 | `concurrency/9` | `/tour/concurrency/9` | 互斥保护、Lock、Unlock 与 defer 的教学关系对应。 |
| 102 | `concurrency/10` | `/tour/concurrency/10` | 并行抓取及按 URL 去重的要求准确，与修订 Example 及映射的并发安全提示一致。 |
| 103 | `concurrency/11` | `/tour/concurrency/11` | 学习资源分类、导览、教程及 Go 博客的概述均能定位到正文链接。 |

## UI 逐项记录

富文本标签、链接目标及变量集合已对照，plain 项按实际消费语境核对。以下结论基于本轮逐 key 比较。

| 索引 | Key | Kind | 中文显示内容 | 结论 |
| ---: | --- | --- | --- | --- |
| 1 | `editor.format` | plain | 格式化 | 通过 |
| 2 | `editor.imports` | plain | 导入 | 通过 |
| 3 | `editor.kill` | plain | 终止 | 通过 |
| 4 | `editor.off` | plain | 关闭 | 通过 |
| 5 | `editor.on` | plain | 开启 | 通过 |
| 6 | `editor.reset` | plain | 重置 | 通过 |
| 7 | `editor.run` | plain | 运行 | 通过 |
| 8 | `editor.syntax` | plain | 语法高亮 | 通过 |
| 9 | `error.not_found` | plain | 404 页面未找到 | 通过 |
| 10 | `execution.build_failed` | plain | Go 构建失败。 | 通过 |
| 11 | `execution.communication_error` | plain | 与远程服务器通信时出错。 | 通过 |
| 12 | `execution.exited` | plain | 程序已退出。 | 通过 |
| 13 | `execution.exited_with_status` | plain | 程序已退出：{status}。 | 通过 |
| 14 | `execution.test_failed` | plain | {count} 个测试失败。 | 通过 |
| 15 | `execution.tests_failed` | plain | {count} 个测试失败。 | 通过 |
| 16 | `execution.tests_passed` | plain | 所有测试均已通过。 | 通过 |
| 17 | `execution.timed_out` | plain | 程序已退出：执行超时。 | 通过 |
| 18 | `execution.vet_failed` | plain | Go vet 检查失败。 | 通过 |
| 19 | `execution.waiting` | plain | 正在等待远程服务器…… | 通过 |
| 20 | `feedback.context` | plain | 上下文 | 通过 |
| 21 | `feedback.issue_body` | plain | 请将上方标题改为对问题的简短描述，并在此添加你的反馈；如有必要请附上代码。 | 通过 |
| 22 | `feedback.issue_title` | plain | x/website/_content/tour: [请替换为简短描述] | 通过 |
| 23 | `feedback.open` | plain | 通过 GitHub Issues 提交反馈 | 通过 |
| 24 | `footer.development_log` | plain | 开发记录 | 通过 |
| 25 | `footer.github` | plain | GitHub | 通过 |
| 26 | `footer.home` | plain | 首页 | 通过 |
| 27 | `footer.unofficial` | plain | 永夜 · 非官方社区多语言翻译项目 | 通过 |
| 28 | `header.about_project` | plain | 关于此项目 | 通过 |
| 29 | `image.equivalent_binary_trees` | plain | 两棵二叉树的形状不同，但中序遍历序列相同：1、1、2、3、5、8、13。第一棵树的根节点为 3，子节点为 1 和 8。节点 1 的子节点为 1 和 2，节点 8 的子节点为 5 和 13。第二棵树的根节点为 8，子节点为 3 和 13。节点 3 的子节点为 1 和 5，节点 1 的子节点为 1 和 2。 | 通过 |
| 30 | `module.basics.description` | rich | 从这里开始，学习这门语言的基础知识。 / 声明变量、调用函数，以及进入下一课前需要了解的一切。 | 通过 |
| 31 | `module.basics.title` | plain | 基础 | 通过 |
| 32 | `module.concurrency.description` | rich | Go 在语言层面提供了并发支持。 / 本模块介绍 goroutine 和通道，以及如何使用它们实现不同的并发模式。 | 通过 |
| 33 | `module.concurrency.title` | plain | 并发 | 通过 |
| 34 | `module.generics.description` | rich | 学习如何在 Go 函数和结构体中使用类型参数。 | 通过 |
| 35 | `module.generics.title` | plain | 泛型 | 通过 |
| 36 | `module.methods.description` | rich | 学习如何为类型定义方法、如何声明接口，以及如何将它们组合起来。 | 通过 |
| 37 | `module.methods.title` | plain | 方法和接口 | 通过 |
| 38 | `module.using_tour.description` | rich | 欢迎来到 Go 编程语言之旅。本教程主要介绍该语言最重要的特性： | 通过 |
| 39 | `module.using_tour.title` | plain | 使用本教程 | 通过 |
| 40 | `navigation.next_page` | plain | 下一页 | 通过 |
| 41 | `navigation.previous_page` | plain | 上一页 | 通过 |
| 42 | `site.architecture_languages` | plain | 公共服务端、模板、CSS、JavaScript、图片和字体等尽量共享；各语言独立维护课程译文、UI 文案、术语与状态。简体中文是第一种交付语言，后续可扩展其他语言。 | 通过 |
| 43 | `site.architecture_playground` | plain | 浏览器中的 Go 示例通过受控的远程 Go 语言演练场代理运行；生产环境不直接开放本地 /socket 代码执行接口。 | 通过 |
| 44 | `site.architecture_title` | plain | 可追踪、受控并可扩展的架构 | 通过 |
| 45 | `site.architecture_upstream` | plain | 项目持续记录官方上游提交，为后续同步官方源码保留可追踪的基线。 | 通过 |
| 46 | `site.browser_title` | plain | 永夜 · Go 语言之旅多语言翻译项目 | 通过 |
| 47 | `site.community_version` | plain | 社区翻译版本 | 通过 |
| 48 | `site.continue_learning` | plain | 继续在 go.dev 学习 | 通过 |
| 49 | `site.continue_learning_description` | plain | Go 语言之旅只是入门。完成本教程后，可以继续前往 go.dev 查阅 Go 官方文档、教程、标准库参考、语言规范和其他学习资源。 | 通过 |
| 50 | `site.continue_learning_title` | plain | 继续学习 Go | 通过 |
| 51 | `site.course_pages` | plain | 课程页面 | 通过 |
| 52 | `site.current_language` | plain | 当前语言 | 通过 |
| 53 | `site.current_projects` | plain | 当前翻译项目 | 通过 |
| 54 | `site.development_environment` | plain | 开发环境 | 通过 |
| 55 | `site.development_log` | plain | 开发记录：《Go 语言之旅多语言翻译项目》 | 通过 |
| 56 | `site.enter_tour` | plain | 进入教程 | 通过 |
| 57 | `site.environment` | plain | 环境 | 通过 |
| 58 | `site.how_it_works` | plain | 项目如何工作 | 通过 |
| 59 | `site.how_it_works_intro` | plain | 课程本地化不是逐句文本替换，而是围绕完整内容单元、可追踪审核状态和可验证发布产物构建的工作流。 | 通过 |
| 60 | `site.intro` | plain | 这是一个由社区维护的 Go 官方学习内容翻译项目。当前首先提供简体中文，后续可自然扩展至其他语言和其他 Go 内容。 | F06 |
| 61 | `site.issue_feedback` | plain | GitHub Issues 问题反馈 | 通过 |
| 62 | `site.language_versions` | plain | 语言版本 | 通过 |
| 63 | `site.latest_release` | plain | 最近发布 | 通过 |
| 64 | `site.no_affiliation` | plain | 本项目与 Go 项目不存在隶属关系，未经 Go 项目授权，也未获得 Go 项目的认可或背书。 | 通过 |
| 65 | `site.official_upstream` | plain | 官方上游 | 通过 |
| 66 | `site.official_version` | plain | 官方 Go 语言之旅 | 通过 |
| 67 | `site.open_official_tour` | plain | 打开官方教程 | 通过 |
| 68 | `site.operations_note` | plain | 本站可能展示广告，以帮助分担服务器、带宽、CDN 等基础设施费用和项目持续维护成本。项目源码保持公开，自行部署时默认不启用本站广告配置。 | 通过 |
| 69 | `site.project_links` | plain | 项目链接 | 通过 |
| 70 | `site.project_status` | plain | 项目状态 | 通过 |
| 71 | `site.source_code` | plain | GitHub 项目源码 | 通过 |
| 72 | `site.start_learning` | plain | 开始学习 | 通过 |
| 73 | `site.title` | plain | Go 语言之旅多语言翻译项目 | 通过 |
| 74 | `site.tour_description` | plain | 面向 Go 编程语言的交互式入门课程。 | 通过 |
| 75 | `site.translation_validation` | plain | 翻译与校验 | 通过 |
| 76 | `site.translation_validation_intro` | plain | 项目尽量保持与官方源码一致的学习体验，并在每次发布前完成校验。 | 通过 |
| 77 | `site.unofficial` | plain | 永夜维护 · 非官方社区多语言翻译项目 | 通过 |
| 78 | `site.upstream_baseline` | plain | 官方源码基线 | 通过 |
| 79 | `site.upstream_commit_time` | plain | 上游提交时间 | 通过 |
| 80 | `site.validation_examples` | plain | 包含可翻译自然语言注释的 Go 示例也进入统一校验流程；其余示例继续直接使用官方源码。 | 通过 |
| 81 | `site.validation_page_unit` | plain | 以完整课程页面作为翻译单位。 | 通过 |
| 82 | `site.validation_present` | plain | 每次发布都会经过 present 解析。 | 通过 |
| 83 | `site.validation_render` | plain | 发布前会检查渲染后的页面。 | 通过 |
| 84 | `site.validation_structure` | plain | 页面结构会与官方源码进行比较。 | 通过 |
| 85 | `site.workflow_process` | plain | 每个翻译单元依次经过翻译、自动校验和翻译质量审核，随后将通过审核的候选译文提升为正式译文，单元进入 ready（就绪）状态，再构建本地化投影并发布。生成的译文绝不会直接发布。 | 通过 |
| 86 | `site.workflow_publish` | plain | 发布时，要求工作流中的所有 TranslationUnit（翻译单元）均处于 ready（就绪）状态，并使用这些正式候选译文构建完整的本地化投影。随后生成用于生产环境的二进制文件、release.json 和 SHA256SUMS，并验证整个发布包的完整性。 | 通过 |
| 87 | `site.workflow_review` | plain | 自动校验保护内容结构，使用 present 解析内容并与官方源码比较，验证渲染结果和页面，以及检查 Example（示例）中的 Go 内容。候选译文仍须经过独立的翻译质量审核，才可提升为正式译文。 | 通过 |
| 88 | `site.workflow_title` | plain | 从 TranslationUnit 到正式发布 | 通过 |
| 89 | `site.workflow_units` | plain | TranslationUnit 统一表示完整的 Page 和符合条件的 Example：Page 是完整的 present.Section，Example 是包含可翻译自然语言注释的完整 .go 文件。 | 通过 |
| 90 | `support.address` | plain | 地址 | 通过 |
| 91 | `support.advertising_title` | plain | 广告说明 | 通过 |
| 92 | `support.asset` | plain | 资产 | 通过 |
| 93 | `support.copied` | plain | 已复制 | 通过 |
| 94 | `support.copy_address` | plain | 复制地址 | 通过 |
| 95 | `support.copy_reference` | plain | 复制支持备注 | 通过 |
| 96 | `support.copy_uid` | plain | 复制 UID | 通过 |
| 97 | `support.intro` | plain | 您也可以自愿支持简体中文版本的持续维护。您的支持将帮助这一语言版本持续维护和发展。 | 通过 |
| 98 | `support.minimum_deposit` | plain | 收款侧最低金额 | 通过 |
| 99 | `support.network` | plain | 网络 | 通过 |
| 100 | `support.platform_help` | plain | 同平台用户可使用 UID 站内转账，具体以平台显示为准。 | 通过 |
| 101 | `support.platform_title` | plain | 平台内转账（可选） | 通过 |
| 102 | `support.reference_help` | plain | 如果付款服务支持备注或付款参考信息，可以使用此值。 | 通过 |
| 103 | `support.reference_label` | plain | 支持备注 | 通过 |
| 104 | `support.section_title` | plain | 支持与运营成本 | 通过 |
| 105 | `support.translation_title` | plain | 支持简体中文版本 | 通过 |
| 106 | `support.uid` | plain | UID | 通过 |
| 107 | `support.usdc_network_only` | plain | 仅通过 Base 网络发送 USDC。 | 通过 |
| 108 | `support.usdt_network_only` | plain | 仅通过 Tron (TRC20) 网络发送 USDT。 | 通过 |
| 109 | `support.wrong_network_warning` | plain | 使用错误的资产或网络可能导致资金损失。 | 通过 |
| 110 | `theme.dark` | plain | 深色主题 | 通过 |
| 111 | `theme.light` | plain | 浅色主题 | 通过 |
| 112 | `theme.system` | plain | 跟随系统 | 通过 |
| 113 | `theme.toggle` | plain | 切换主题 | 通过 |
| 114 | `toc.title` | plain | 目录 | 通过 |
| 115 | `tour.list_description` | plain | 浏览 Go 语言之旅的模块和课程：一门面向 Go 编程语言的交互式入门课程。 | F05 |
| 116 | `tour.list_heading` | plain | 欢迎来到 Go 语言之旅 | 通过 |
| 117 | `tour.list_title` | plain | 课程目录 — Go 语言之旅 | 通过 |
| 118 | `tour.title` | plain | Go 语言之旅 | 通过 |

## Article metadata 逐项记录

| Article | 中文标题 | 核对点 |
| --- | --- | --- |
| `basics.article` | 包、变量和函数 | 根级标题与副标题保留程序基本组成，三个课程归属一致。 |
| `concurrency.article` | 并发 | 并发构造属于语言层面，副标题及模块含义一致。 |
| `flowcontrol.article` | 流程控制语句：for、if、else、switch 和 defer | 控制语句关键词与课程覆盖相符，副标题说明控制代码流程。 |
| `generics.article` | 泛型 | 类型参数、泛型编程与代码中使用泛型对应。 |
| `methods.article` | 方法和接口 | 方法与接口的构造和对象行为主题对应。 |
| `moretypes.article` | 更多类型：结构体、切片和映射 | 标题和副标题分别保留结构体、切片、映射及副标题中的数组。 |
| `welcome.article` | 欢迎！ | 导航和运行代码的用途与欢迎模块和课程正文一致。 |

## Other surfaces 逐项记录

| 索引 | 第一方文件 | 核对点 |
| ---: | --- | --- |
| 1 | `internal/tour/languages.go` | 核对 66 个可见语言条目的语言名、自名与 URL 绑定，zh-CN 当前项、English 官方目标及北京时间格式明确。 |
| 2 | `internal/tour/tour.go` | 核对首屏 UI 和模块消息注入、首页与列表 metadata 来源、正文与示例装配及正式三个退出消息键。 |
| 3 | `internal/tour/production.go` | HTTP 生产和 Preview 传输、编译和格式化错误的浏览端出口与调用方匹配。两项旧提示键仅出现在参考元数据。 |
| 4 | `internal/tour/project.go` | 项目、Issues、上游、备案和作者身份对应模板。zh-CN 支持区选择国内收款方式，币种和平台字段是另一个受众配置。 |
| 5 | `internal/tour/seo.go` | 正式 hostname、根页、目录、课程 canonical 与 sitemap 全部基于相同 origin 和 route，课程描述按路径绑定。 |
| 6 | `_content/js/playground.js` | 完整核对 HTTP 运行输出、构建、检查、测试与三个退出分支。原始诊断、用户输出和通用独立 Playground helper 与 Tour 界面消息可区分。 |
| 7 | `_content/tour/static/js/app.js` | 核对课程起始路由、列表路由及旧锚点消费入口。实际旧链接错配见 S01。 |
| 8 | `_content/tour/static/js/controllers.js` | 上一页和下一页可访问名称跟随真实目的地，首尾回目录。编辑器动作和状态读自 UI catalog。 |
| 9 | `_content/tour/static/js/directives.js` | 核对目录标题、反馈标题及 Issues 目标。目录、反馈和部分编辑器控制的键盘语义问题见 S02。 |
| 10 | `_content/tour/static/js/page.js` | 核对教程高亮和跳转、三档主题及语言菜单 Escape 后的焦点回归。 |
| 11 | `_content/tour/static/js/services.js` | 核对 Browser title、description、canonical 的动态拼接、课程读取、格式化与用户诊断路径。 |
| 12 | `_content/tour/static/js/support.js` | 成功复制后显示本地化状态并经 aria-live 宣告，复制错误路径本身没有写入英文可见文案。 |
| 13 | `_content/tour/static/js/values.js` | 模块顺序、Issues 配置和教程快捷键来源明确。旧锚点映射的实际落点错配见 S01。 |
| 14 | `_content/tour/template/action.tmpl` | 核对课页标题、正文、列表、链接的模板边界，二叉树图片使用明确绑定的替代文本键。 |
| 15 | `_content/tour/template/home.tmpl` | 核对首页标题、非官方说明、徽标首页替代文本、项目链接、状态、语言列表和支持区动态绑定。 |
| 16 | `_content/tour/template/index.tmpl` | 核对 Tour canonical、title/description、语言选择、主题、页脚、徽标及两个页首交互入口。 |
| 17 | `_content/tour/static/partials/editor.html` | 核对编辑器的符号翻页名称、页码、文件栏与动作显示，键盘语义问题见 S02。 |
| 18 | `_content/tour/static/partials/feedback-button.html` | 反馈图标从 feedback.open 取得标题，真实绑定为 GitHub Issues，控件语义见 S02。 |
| 19 | `_content/tour/static/partials/lesson.html` | 核对课程标题、描述和 /tour/ 课程链接的组合。 |
| 20 | `_content/tour/static/partials/list.html` | 列表标题、模块 rich 描述、课程标题及副标题从同一套正式数据绑定。 |
| 21 | `_content/tour/static/partials/toc-button.html` | 目录图标标题取 toc.title，入口控件语义见 S02。 |
| 22 | `_content/tour/static/partials/toc.html` | 目录层级与页序、课程链接及标题对应，折叠控制语义见 S02。 |

## Example 组合上下文

| Example | 对应 Page | 核对点 |
| --- | --- | --- |
| `example:basics/numeric-constants.go` | `/tour/basics/16` | Big/Small 移位运算与数值常量课页相符。 |
| `example:basics/type-inference.go` | `/tour/basics/14` | 修改 v 的注释与类型推断试验相符。 |
| `example:concurrency/channels.go` | `/tour/concurrency/2` | 发送和接收方向与通道课页的箭头示例一致。 |
| `example:concurrency/exercise-equivalent-binary-trees.go` | `/tour/concurrency/8` | Walk/Same 签名与第二页练习及树的值传递要求一致。 |
| `example:concurrency/exercise-web-crawler.go` | `/tour/concurrency/10` | Fetch、并行抓取和 URL 去重的修订注释与 Page 和 SEO 一致。 |
| `example:concurrency/mutex-counter.go` | `/tour/concurrency/9` | 互斥锁、Inc 和 Value 的注释与教学场景一致。 |
| `example:flowcontrol/if-and-else.go` | `/tour/flowcontrol/7` | if 声明作用域及后续 v 的注释与课页相符。 |
| `example:generics/index.go` | `/tour/generics/1` | Index 的切片、T 和 comparable 在代码及课页一致。 |
| `example:generics/list.go` | `/tour/generics/2` | List 的类型参数与单向链表的教学描述相符。 |
| `example:methods/exercise-reader.go` | `/tour/methods/22` | MyReader 和 Read 的签名与 Reader 练习一致。 |
| `example:methods/exercise-stringer.go` | `/tour/methods/18` | IPAddr 的 String 签名与点分地址练习一致。 |
| `example:methods/interfaces-are-satisfied-implicitly.go` | `/tour/methods/10` | M 和 I 表达隐式接口实现，与课页一致。 |
| `example:methods/interfaces.go` | `/tour/methods/9` | Vertex 的值和指针实现差异与课页的编译提示一致。 |
| `example:moretypes/append.go` | `/tour/moretypes/15` | nil 切片、append 增长和追加多个元素与正文对应。 |
| `example:moretypes/exercise-fibonacci-closure.go` | `/tour/moretypes/26` | 闭包返回 int，与 fibonacci 的数列练习一致。 |
| `example:moretypes/pointers.go` | `/tour/moretypes/1` | i、j 的取址、读取和写入与指针课页对应。 |
| `example:moretypes/slice-len-cap.go` | `/tour/moretypes/11` | 长度为零、扩展和重切片按正文演示。 |
| `example:moretypes/slices-of-slice.go` | `/tour/moretypes/14` | 井字棋与嵌套切片练习对应。 |
| `example:moretypes/struct-literals.go` | `/tour/moretypes/5` | Vertex 值、隐式零值和指针与结构体字面量说明相符。 |

## 重点组合检查

- `footer.home` 同时为首页与 Tour 页首两个独立首页图片链接提供「首页」。翻页符号按实际目标使用「上一页」「下一页」或目录。
- `concurrency/7` 的 `tree.png` 绑定教学替代文本，两个树形描述与英文逐一对应，所列中序值均为 1、1、2、3、5、8、13，并与页内序列一致。
- 反馈名称准确指向项目 Issues 列表。运行正常退出、带状态退出与 HTTP 执行超时分别消费经核对的中文键，状态仍只有一个 `{status}`。
- 修订的 9 个 Page 与爬虫 Example 的题意、路由、关联摘要和示例装配相符，本次修订范围内未发现组合回归。

## 预检依据与停止点

- `docs/LANGUAGE_DEFECT_EXHAUSTION.md`
- `AGENTS.md`
- `docs/WORKFLOW_HANDOFF.md`
- `docs/CHATGPT_LANGUAGE_GENERATION.md`
- `docs/COURSE_SEO_METADATA.md`
- `docs/GLOSSARY_REVIEW.md`
- `docs/LOCALE_SURFACE_REVIEW.md`
- `docs/TRANSLATION_QUALITY_REVIEW.md`

`DOCS_CHECK=PASS` · `REMOTE_CALLS_USED=0` · `STOP=before-tour-surface-record`

## Final decision

- decision: `failed`
