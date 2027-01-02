# Connector for Bose

[![android](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/android.yml) [![apple](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml/badge.svg)](https://github.com/EvilIrving/bose-control/actions/workflows/apple.yml) [![pages](https://img.shields.io/badge/website-GitHub%20Pages-blue)](https://evilirving.github.io/bose-control/)

[官网](https://evilirving.github.io/bose-control/) · [English](README_en.md) · [简体中文](README.md) · [隐私政策](docs/privacy.md)

在 iOS、macOS 与 Android 上直接调节 Bose 耳机。不弹登录窗、不联网，也不会在后台推送固件更新。

## 主要功能

- 常用调节全部放在第一页：听音模式切换与新建场景、0–10 十档消噪与防风噪、沉浸音频（关闭 / 静态 / 动态）、多设备音源切换、三段或五段均衡器与音量滑轨，不用一层层跳子菜单。
- 按连接机型实际支持的能力排布界面：分体耳塞显示左耳、右耳与充电盒独立电量及单耳摘下自动通透；QC35 自动切换四档消噪；开放式 Ultra Open 自动收起消噪区。
- 低频设置集中在一页完成：快捷方式、触摸控制、记住上次模式、多点连接、自动播放与暂停、戴上自动接听、说话自动通透、通话耳返、语音提示语种、自动关机、带摘下确认的查找耳机提示音、耳机改名与诊断日志导出。
- 三端原生集成：
  - iOS：蓝牙直连、桌面模式切换小组件与图标长按快捷菜单。
  - macOS：支持经典蓝牙 SPP 与低功耗蓝牙双通道，提供菜单栏弹窗（快捷键 `⌥B`）与双栏主窗口。
  - Android：支持经典蓝牙 SPP 与 BLE GATT（`requestMtu(517)` + 显式 CCCD 订阅）直连及系统边缘手势返回。

## 兼容机型与协议矩阵

连接后读取 `BMAP [0.3]` 产品 ID（覆盖 108 款型号表与 8 套手绘线稿），按耳机真实回包渲染控制项：

| 机型系列 | 产品 ID 示例 | 消噪通道 | 模式槽位 | 机型能力 |
| --- | --- | --- | --- | --- |
| QC Ultra 2 / QC Ultra 头戴式 | `4082` `4066` | `[31.10]` 0–10 级 + 防风噪 | 48B 读 / 40B 写 | 沉浸音频、多点音源、剩余续航小时数 |
| QC Ultra Earbuds (1/2 代) / QC Earbuds II | `4062` `4072` `4064` | `[31.10]` 0–10 级 + 防风噪 | 48B 读 / 40B 写 | `L / R / Case` 三段电量、单耳摘下自动通透 |
| QuietComfort Headphones / QC45 / NC700 | `4075` `4039` `4024` | `[1.5]` 0–10 级连续消噪 | 47B 读 / 39B 写 | 三频均衡器、多点音源、通话耳返 |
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

构建产物位于 `dist/Connector-1.0.0-macos_arm64/Connector.app` 与 `dist/releases/connector-1.0.0-android-arm64.apk`。

手绘字库（`Quiet Sketch` Regular 400 / Bold 700）、图标与耳机线稿生成脚本详见 [tools/handcraft/README.md](tools/handcraft/README.md)。

## 商标与声明

Bose、QuietComfort 等名称仅用于标识兼容的耳机型号，相关商标归 Bose Corporation 所有。Connector for Bose 为个人开发的第三方工具，与 Bose Corporation 无隶属或官方合作关系。
