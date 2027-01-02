# Connector for Bose 隐私政策 / Privacy Policy

更新日期：2027-01-02

Connector for Bose 是一款不设账号、不联网的本地蓝牙耳机控制软件，支持 iOS、macOS 与 Android。以下说明应用在本地读写的数据与权限用途。

## 不收集任何用户数据

- 没有注册或登录，不设账号体系。
- 不含统计分析、广告追踪、崩溃上报或第三方数据 SDK。
- 不向任何服务器发起网络请求，所有声音与按键设置都通过蓝牙直接写入耳机。

## 仅保存在你设备本地的数据

| 内容 | 用途 | 位置 |
| --- | --- | --- |
| 首屏信笺已读标记、内购赞助状态 | 记住首次打开状态与内购回执 | 本机应用私有存储 |
| 耳机名称、蓝牙地址、型号、电量与声学状态 | 在界面与桌面小组件显示实时状态 | 内存与本机小组件共享容器，连接时从耳机读取 |
| 本地蓝牙诊断日志 | 排查蓝牙握手与耳机回包问题，仅在你点击「导出」时生成文件 | 应用私有目录（单文件 1 MiB 滚动，超过 10 MiB 或 7 天自动清理） |

诊断日志包含耳机型号、传输方式与十六进制通信报文，不会自动上传。点击导出后文件只保存在你选择的位置，可随时删除。

## 系统权限

- 蓝牙权限：用于发现已配对的 Bose 耳机并读写耳机设置。
- 定位权限（仅部分 Android 系统）：部分 Android 系统要求开启定位权限才能扫描低功耗蓝牙广播；应用不读取、不记录任何地理位置信息。
- 应用内购买（仅 iOS 与 macOS App Store 版本）：仅通过 Apple StoreKit 2 处理自愿赞助，所有耳机功能免费开放。

## 联系方式

政策更新会直接同步至本页面。如有疑问，可发邮件至 `jescain2024@gmail.com` 或在 GitHub 提交 Issue：
<https://github.com/EvilIrving/bose-control/issues>

---

# Privacy Policy (English)

Updated: 2027-01-02

Connector for Bose controls Bose headphones over Bluetooth without an account or internet connection on iOS, macOS, and Android.

## Zero Data Collection

- No account or sign-in.
- No analytics, advertising, crash reporting, or third-party tracking SDKs.
- No server requests; all audio and button settings are written directly to your headphones over Bluetooth.

## Data Stored Locally on Your Device

| Data | Purpose | Location |
| --- | --- | --- |
| Intro note read flag and tip status | Remember first-launch state and optional patronage receipt | App-private local storage |
| Headphone name, Bluetooth ID, model, battery, and audio state | Render live controls and Home Screen / Desktop widgets | Memory and local App Group widget container, refreshed from the headphones on connect |
| Rolling diagnostic logs | Troubleshoot Bluetooth communication; exported only when you tap Export | App-private folder, rotated at 1 MiB per file (max 10 MiB or 7 days) |

Diagnostic logs contain headphone model info and packet bytes. They are never uploaded automatically and can be deleted at any time.

## Permissions

- Bluetooth: required to connect to paired Bose headphones and read or update settings.
- Location (certain Android ROMs only): some Android vendor systems require location permission for BLE scanning; the app never reads or stores your geographic location.
- In-App Purchase (iOS and macOS App Store builds only): used solely via Apple StoreKit 2 for optional one-time support; every headphone control feature works for free.

## Contact

Updates to this policy are published in this file. For questions, email `jescain2024@gmail.com` or open an issue at:
<https://github.com/EvilIrving/bose-control/issues>
