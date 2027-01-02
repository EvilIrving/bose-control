# Bose Connector 1.0

[![android](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml) [![apple](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml) [![pages](https://img.shields.io/badge/website-GitHub%20Pages-blue)](https://evilirving.github.io/bose-control/)

[官网](https://evilirving.github.io/bose-control/) · [English](README_en.md) · [简体中文](README.md) · [隐私政策](docs/privacy.md)

不弹登录窗、不传云端数据、不后台推送固件，通过本地蓝牙直接控制你的 Bose 耳机。

1.0 版本采用 `NSGo` 纯 Go 原生跨端架构与全套原创黑白手绘视觉重制，覆盖 **iOS**、**macOS**（菜单栏常驻弹窗 + 桌面双栏工作台）与 **Android**。

## 1.0 核心体验

- **致戴上耳机的你（首屏手绘信笺）**：首次打开用一页宣纸黑白手绘卡片讲清三件事（先在系统蓝牙配好耳机、日常调节全部留在首屏、纯本地离线运行原样保留固件），全功能免费开放。
- **顶部单点切机与 2.5 秒重连宽限**：多副已配对耳机横排置顶，曜石黑实心代表当前在线，白底描边代表待唤醒，蓝牙短暂波动期间保留 2.5 秒宽限态不闪跳、不丢推子位置。
- **首屏无卡片原位直控（零二级跳转方块）**：
  - 听音场景单点直切（安静 / 感知外界 / 沉浸 / 自定义场景），支持离线新建场景并同步进耳罩实体长按循环。
  - 十档消噪墨线刻度尺（`0–10` 拖动或单点刻度直跳）与防风噪胶囊同排；旧款 QC35 自动切换四档消噪，开放式 `Ultra Open` 自动隐藏消噪区。
  - 沉浸音频（`关闭 | 静态 | 动态`）三段直切；分体耳塞自动展示 `左 / 右 / 盒` 三枚独立电量与「单耳摘下自动通透」开关。
  - 双机多点音源（`MacBook Pro` / `iPhone` / `iPad`）直接在首屏点击连接或断开，以及触发新配对。
  - 均衡器预设单点切换，点击右侧频段摘要在当前行原位展开三频/五频推子（带 `0 dB` 中心刻度与归零），底部音量与静音行始终可见。
- **二级偏好零三级子页面**：右耳长按快捷键、机身触摸表面、开机恢复上次模式、双机多点总开关、摘下暂停、戴上接听、对话转通透、通话自声、语音播报语种、闲置关机、带防伤耳确认抽屉的「查找耳机高频鸣叫」、耳机改名与本地十六进制协议诊断导出一页排齐。
- **原生桌面与系统集成**：
  - **iOS**：CoreBluetooth FEBE 直连、桌面交互模式小组件（WidgetKit）与 Universal Purchase 通用购买。
  - **macOS**：支持 `IOBluetooth` 经典蓝牙 RFCOMM SPP 与 CoreBluetooth BLE 双通道自动回退，提供菜单栏常驻直控弹窗（全局快捷键 `⌥B`）与 `840×624` 桌面双栏工作台。
  - **Android**：支持已配对经典蓝牙 SPP 与 BLE GATT（`requestMtu(517)` + 显式 CCCD 订阅）双栈直连及 `48dp` 触控规范。

## 兼容机型与能力自适应

连接后先读取 `BMAP [0.3]` 产品 ID（内置官方 108 款产品表与 8 套手绘硬件线稿），再按固件真实回包决定渲染哪些控制项：

| 机型系列 | 产品 ID 示例 | 消噪通道 | 模式槽位 | 特殊能力适配 |
| --- | --- | --- | --- | --- |
| QC Ultra 2 / QC Ultra 头戴式 | `4082` `4066` | `[31.10]` 0–10 级 + 防风噪 | 48B 读 / 40B 写 | 沉浸音频、多点音源、剩余续航小时数 |
| QC Ultra Earbuds (1/2 代) / QC Earbuds II | `4062` `4072` `4064` | `[31.10]` 0–10 级 + 防风噪 | 48B 读 / 40B 写 | `L / R / Case` 三段电量、单耳摘下自动通透 |
| QuietComfort Headphones / QC45 / NC700 | `4075` `4039` `4024` | `[1.5]` 0–10 级连续消噪 | 47B 读 / 39B 写 | 三频均衡器、多点音源、通话自声 |
| QC Earbuds (一代) | `402f` | `[1.5]` 0–10 级连续消噪 | 44B 只读 | `L / R / Case` 电量、预设模式切换 |
| QC35 / QC35 II | `400c` `4020` | `[1.6]` 四档 ANR（关/低/防风/高） | 无 | 自动跳过不支持的模式表与 EQ 请求 |
| Ultra Open Earbuds | `4068` | 开放式自动隐藏消噪 | 48B 读 / 40B 写 | 沉浸音频、三频 EQ、多点音源 |

## 构建与测试

环境要求：Go `1.27+`（NSGo 工具链由 `go.mod` 自动管理）。

```bash
# 运行 BMAP 协议竞态测试与三端 UI 集成测试
go test -v -race ./internal/bmap
go tool nsgo test -v . ./internal/bmap

# 检查 macOS、iOS 与 Android 四目标编译与多语言目录
go tool nsgo check -target macos_arm64,macos_x64,ios,android_arm64

# 构建 macOS 原生应用与 Android 安装包
go tool nsgo build -target macos_arm64,android_arm64 -installers=false
```

构建产物位于 `dist/Bose Connector-1.0.0-macos_arm64/Bose Connector.app` 与 `dist/releases/bose-connector-1.0.0-android-arm64.apk`。

若需重新生成单一字族手绘字库（`Quiet Sketch` Regular 400 / Bold 700，8,935 字形）、101 枚手绘图标、8 款耳机线稿与 10 语种印章素材，详见 [tools/handcraft/README.md](tools/handcraft/README.md)。

## 商标与独立声明

Bose、QuietComfort 等名称仅用于标识兼容的硬件设备型号，相关商标归 Bose Corporation 所有。Bose Connector 为独立第三方本地工具，与 Bose Corporation 无隶属或官方合作关系。
