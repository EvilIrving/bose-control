# AGENTS.md

Bose Connector 1.0：基于 `NSGo (github.com/nsgo-dev/nsgo v0.7.0)` 构建的纯本地黑白手绘风 Bose 耳机三端原生控制工具（iOS、macOS、Android）。不弹登录窗、不传云端数据、不后台推送固件。

对外产品名称固定为 `Bose Connector`，仓库目录 `web-bose-control`、Apple Universal Purchase App ID `6827714242` 与 Bundle ID `cain.com.bosecontrol` 保持不变。

## 权威设计与协议文档索引

- 项目概览与多语言说明：[README.md](README.md) · [README_en.md](README_en.md)
- 交互与黑白手绘视觉规范：[design.md](design.md)
- Figma 唯一设计真源：`https://www.figma.com/design/RxtAiv11kHC9HoQJdNmCDu/Bose-Connector`
- 自研手绘字体、手绘图标、耳机线稿与宣纸印章生成管线：[tools/handcraft/README.md](tools/handcraft/README.md)
- 官网页面与隐私政策（GitHub Pages 同步源）：[site/index.md](site/index.md) · [site/en.md](site/en.md) · [docs/privacy.md](docs/privacy.md)
- 本地专有商店资料（仅本机保留，已列入 `.gitignore` 不入公开仓库）：`docs/purchase.md`（StoreKit 2 通用买断配置）、`docs/app-store-listing.md`（App Store 商店元数据与提审文案）

## 代码架构

```
.
├─ nsgo.yaml / go.mod           三端应用清单、权限、桌面小组件与 Go 依赖
├─ main.go / app.go             应用入口、蓝牙会话生命周期、2.5s 断流宽限态与乐观状态派发
├─ theme.go / embed_assets.go   纯黑白双模调色板、自绘墨线滑轨（monoSlider）、单一字族 Quiet Sketch（Regular/Bold，8935 字形）与手绘 SVG 内嵌
├─ view_letter.go               首次启动「致戴上耳机的你」手绘信笺与等待唤醒页
├─ view_home.go                 顶栏单点切机胶囊条、一级无卡片原位直控流与新建听音场景半屏抽屉
├─ view_settings.go             二级零三级页面硬件偏好、内联改名、买断赞助、诊断导出与鸣叫防伤耳确认抽屉
├─ view_desktop.go              macOS 菜单栏常驻直控弹窗（394×548，⌥B）与桌面双栏工作台（840×624）
├─ widgets.go / patronage.go    iOS/macOS 交互桌面小组件快照同步与 StoreKit 2 买断赞助
├─ capture_dev.go / app_test.go BOSE_DEMO=1 原生界面自动截图、三端无头 UI 集成测试与 Quiet Sketch 全仓零缺字门禁
├─ bt_manager.go                跨平台蓝牙驱动抽象与 BOSE_DEMO=1 多机型模拟驱动
├─ bt_apple.go                  iOS/macOS CoreBluetooth FEBE GATT（0xFEBE + Secure/Unsecure 特征）
├─ bt_macos_spp.go / bt_ios_spp.go  macOS IOBluetooth 已配对设备与经典蓝牙 RFCOMM 0x1101 SPP 直连（失败自动回退 BLE）
├─ bt_android.go / java/        Android 经典蓝牙 SPP + BLE GATT（requestMtu(517) + 显式写 CCCD 0x2902）双栈桥接
├─ locales/                     10 语种文案目录（en、zh-Hans、zh-Hant、ja、ko、de、fr、es、pl、ru）与生成代码（catalog_gen.go）
└─ internal/bmap/               纯 Go BMAP 协议引擎
    ├─ packet.go                4 字节帧头、Operator 0..7、23 种错误码、BLE 0x00 前缀与 (last<<4)|idx 分包重组
    ├─ broadcast.go             8 种厂商广播格式（0x9E、0x00/0x10、0x01..0x05、0x41 充电盒三电实时解析）
    ├─ products.go / profiles.go  108 款产品 ID 映射与机型能力差异矩阵（ultra2、ultra2-earbuds、prince、qc35、qc-earbuds、ultra-open）
    ├─ codecs.go                全量声学与硬件设置编解码（[31.x] 场景、消噪、沉浸、多点音源、三/五频 EQ、佩戴、语音、鸣叫）
    ├─ session.go               MAX_IN_FLIGHT=4 并发通道、首屏先认 [0.3] 产品 ID 两段式探测与主动 STATUS 监听
    ├─ simulator.go / bmap_test.go  离线多机型固件协议模拟器与分包/广播/编解码竞态测试
    └─ probe_diag.go            1 MiB × 10（7 天）滚动 JSONL 本地日志与完整十六进制能力探测报告
```

## 核心工程约束

1. 纯黑白手绘视觉与单一字族：界面仅使用纯中性黑白灰令牌（浅色 `#FFFFFF / #F6F6F6 / #EFEFEF / #E6E6E6 / #767676 / #111111`，深色玄墨 `#0D0D0D / #171717 / #222222 / #262626 / #8E8E8E / #F5F5F5`，RGB 通道零偏色），全局 `Sans` 与 `Mono` 统一绑定单一自研手绘字族 `"Quiet Sketch"`（`QuietSketch-Regular.ttf` 400 + `QuietSketch-Bold.ttf` 700，禁止逗号多字体回退栈），所有滑轨统一走 `renderMonoSlider`，禁止泄露系统默认蓝或厂商官方商标。
2. 一级原位直控、零三级子页面：高频操作（切耳机、切模式、0–10 消噪与防风噪、沉浸音频、双机音源直切、均衡器预设与原位展开推子、音量）全部留在首屏单点或单拖完成，禁止做成跳转二级页的入口方块；低频硬件设置全部在二级页行内开关或胶囊修改。
3. 按固件回包能力驱动渲染：先读 `[0.3]` 产品 ID 命中 `internal/bmap/profiles.go`，仅渲染耳机真实回包支持的控制块（如 `Ultra Open` 整块隐藏消噪，`QC35` 自动渲染四档 ANR，耳塞显示 `L / R / 盒` 三电与单耳摘下自动通透）。
4. 协议安全边界：
   - 空间校准 `[5.17]` 仅允许只读，严禁写入（写入错误姿态参数会破坏耳机空间音频校准）。
   - 模式配置 `[31.6]` 缺失字段用指针 `nil` 表达，禁止把不支持的风噪或消噪位当成 `false` 写回耳机。
   - 查找耳机高频鸣叫 `[7.7]` 触发前先经过 `sheet-chirp-confirm` 未佩戴防伤耳确认抽屉。
   - Android BLE 连接在订阅特征通知后显式调用 `requestMtu(517)` 并写入 CCCD 描述符（`00002902-0000-1000-8000-00805f9b34fb`）。

## 常用开发与验证命令

```bash
# 重新生成多语言目录（修改 locales/*.yaml 后执行）
go tool nsgo i18n

# 重新编译 Android 蓝牙桥接 DEX JAR（仅修改 java/BoseBtView.java 后执行）
./java/build.sh

# 校验手绘字库、纯中性黑白灰阶与 108 款型号映射契约
node tools/handcraft/verify_assets.mjs

# 运行协议引擎并发竞态测试、单一字族零缺字门禁与三端（iOS / Android / macOS）无头 UI 集成测试
go test -v -race ./internal/bmap
go tool nsgo test -v . ./internal/bmap

# 静态检查全平台编译目标与 i18n 完整性
go tool nsgo check -target macos_arm64,macos_x64,ios,android_arm64

# 构建 macOS 原生应用包与 Android APK
go tool nsgo build -target macos_arm64,android_arm64 -installers=false

# 启动多机型演示环境做真实原生渲染截图核验
BOSE_DEMO=1 "./dist/Bose Connector-1.0.0-macos_arm64/Bose Connector.app/Contents/MacOS/Bose Connector"
```
