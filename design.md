# Design: Connector for Bose 1.0

## System
- Genre: modern-minimal + monochrome hand-drawn craft
- Posture: 纯粹黑白，主标题自解释，零多余副标题与内部术语，高频一级原位直控，低频二级发丝线收口
- References: AirSend v5 顶栏单点直选胶囊与无卡片 1px 发丝线直控流 + 喜茶 GO 白纸黑线手绘骨架 + Apple HIG 44pt / Material 3 48dp 触控规范

## Tokens
```css
:root {
  --color-canvas: #FFFFFF;         /* Dark: #0D0D0D */
  --color-subtle: #F6F6F6;         /* Dark: #171717 */
  --color-wash: #EFEFEF;           /* Dark: #222222 */
  --color-fill-active: #111111;    /* Dark: #F5F5F5 */
  --color-ink: #111111;            /* Dark: #F5F5F5 */
  --color-muted: #767676;          /* Dark: #8E8E8E */
  --color-on-fill: #FFFFFF;        /* Dark: #0D0D0D */
  --color-border-ink: #111111;     /* Dark: #F5F5F5 */
  --color-hairline: #E6E6E6;       /* Dark: #262626 */
  --font-sans: "Quiet Sketch";     /* Sole unified typeface (Regular 400 + Bold 700 + Tabular Numerals, 8,900+ multi-script glyphs) */
  --radius-card: 14px;
  --radius-sheet: 26px;
  --radius-pill: 999px;
}
```

## Key Forms & Motion
- 原生页面栈与手势返回：移动端与单栏窗口通过 `base.NewNav` + `core.Screen` 管理主页、设置与一封信，iOS 支持左边缘跟手视差右滑返回，Android 14+ 支持左右双边缘预测式返回手势，不生切页面。
- 顶栏单点直选：顶栏左侧横向平铺已配对耳机胶囊（曜石黑实心加圆点代表当前在线，白底描边代表可切目标），单台零点击直连，多台单点切换；右侧并列 44pt 一封信与设置圆钮，不贴多余技术标签。
- 一级无卡片发丝线直控流：紧凑手绘机型与电量续航下方以 1px 发丝线直接排列日常高频控件（听音模式胶囊带与加号、0 至 10 十档刻度消噪滑轨及防风噪胶囊、沉浸音频关闭/静态/动态三段胶囊、多点音源连接/断开胶囊行、均衡器快捷预设胶囊及原位展开三段/五段推子、通栏墨线音量轨），未回包能力整行隐藏，零多余副标题。
- 二级设置与防伤耳确认：快捷方式、触摸控制、记住模式、多点连接、佩戴与通话、语音与自动关机、查找耳机、改名、支持独立开发及诊断日志导出统一归入设置页，每行单标题无副标题复述，不露内部回包计数；查找耳机播放前弹出摘下耳机确认抽屉。
- 致用户的一封信：白纸纯文字三短段平实白话（为什么写这个小工具、先连系统蓝牙打开即用、非官方且免费），无灰框步骤卡、无邮戳印章，支持顶栏返回与边缘手势侧滑退回。
- 三端原生形态：iOS 与 Android 采用单屏拇指直控流（44pt / 48dp 热区）配桌面交互小组件；macOS 以状态栏 394×548 弹窗（快捷键 `⌥B`）为主入口，辅以 840×624 双栏主窗口。
