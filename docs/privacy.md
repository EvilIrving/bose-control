# Bose Connector 隐私政策 / Privacy Policy

更新日期：2027-01-02

Bose Connector 是一款不登录、不联网的纯本地耳机控制工具，支持 iOS、macOS 与 Android。以下列出应用接触到的全部本地数据。

## 不收集任何用户数据

- 不设账号体系，无需注册或登录。
- 不含统计分析、广告追踪、崩溃上报或第三方数据 SDK。
- 应用不向任何服务器发送网络请求，声学参数与自定义模式均通过本地蓝牙直接写入耳机硬件。

## 仅留在你设备本地的数据

| 内容 | 用途 | 位置 |
| --- | --- | --- |
| 首屏信笺已读标记、内购回执状态 | 记住首次阅读状态与通用买断赞助状态 | 本机应用私有偏好目录 |
| 耳机名称、蓝牙地址、型号、固件号、电量与声学状态 | 在界面与桌面小组件展示实时状态 | 内存与本机小组件共享容器，重连时直接从耳机读取 |
| 本地蓝牙诊断日志与探测报告 | 排查蓝牙握手与固件回包差异，仅在你主动点击「导出诊断」时生成导出文件 | 应用私有目录（单文件 1 MiB 滚动，上限 10 MiB 或 7 天自动淘汰） |

诊断日志包含耳机型号、传输方式、BMAP 十六进制收发报文与错误码，不会自动上传。点击「导出诊断」生成的文本仅保存在你本机指定位置，可随时删除。

## 系统权限

- 蓝牙权限：用于发现已配对或附近的 Bose 耳机并读写声学设置。
- 定位权限（仅部分 Android 系统）：部分 Android 厂商系统要求开启定位权限才能扫描低功耗蓝牙（BLE）广播；应用不读取、不记录也不上传任何地理位置信息。
- 应用内购买（仅 iOS 与 macOS App Store 版本）：仅用于处理自愿买断赞助（Apple StoreKit 2），所有耳机控制功能均免费开放。

## 联系与反馈

政策更新将直接同步至本文件。如有隐私或数据相关问题，请提交 Issue：
<https://github.com/EvilIrving/bose-control/issues>

---

# Privacy Policy (English)

Updated: 2027-01-02

Bose Connector controls Bose headphones locally over Bluetooth without an account or internet connection on iOS, macOS, and Android.

## Zero Data Collection

- No account or sign-in.
- No analytics, advertising, crash reporting, or third-party tracking SDKs.
- The app makes zero cloud telemetry requests; all acoustic parameters and custom listening modes are written directly to your headphones over local Bluetooth.

## Data Stored Locally on Your Device

| Data | Purpose | Location |
| --- | --- | --- |
| Welcome letter seen flag and patronage status | Remember first-launch onboarding and optional tip status | App-private local storage |
| Headphone name, Bluetooth ID, model, firmware, battery, and acoustic state | Render live controls and Home Screen / Desktop widgets | Memory and local App Group widget container, refreshed from the headphones on connect |
| Rolling diagnostic logs and capability probe report | Troubleshoot Bluetooth handshakes; exported only when you tap Export Report | App-private folder, rotated at 1 MiB per file (max 10 MiB or 7 days) |

Diagnostic logs may include headphone names, transport types, raw BMAP packet bytes, and error codes. They are never uploaded automatically and can be deleted at any time.

## Permissions

- Bluetooth: required to discover paired or nearby Bose headphones and read or update acoustic settings.
- Location (certain Android ROMs only): some Android vendor ROMs require location permission for BLE scanning; the app never reads, stores, or transmits your geographic location.
- In-App Purchase (iOS and macOS App Store builds only): used solely via Apple StoreKit 2 for optional one-time patronage; every headphone control feature is unlocked for free.

## Contact

Updates to this policy are published in this file. For questions, open an issue at:
<https://github.com/EvilIrving/bose-control/issues>
