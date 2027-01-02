# Design: Bose Connector 1.0

## System
- Genre: modern-minimal + monochrome hand-drawn craft
- Posture: 纯粹黑白，手绘拙趣，高频一级原位直控，低频二级发丝线收口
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
  --font-sans: "Quiet Sketch";     /* Sole unified typeface (Regular 400 + Bold 700 + Tabular Numerals, 8,935 multi-script glyphs) */
  --font-mono: "Quiet Sketch";
  --radius-base: 10px;
  --radius-card: 14px;
  --radius-sheet: 26px;
  --radius-pill: 999px;
}
```

## Key Forms & Motion
- 顶栏单点直选与宽限稳态：顶栏左侧横向平铺已配对耳机胶囊（曜石黑实心加圆点代表当前在线，白底描边代表可切目标，2.5s 闪断宽限期不丢状态），单台零点击直连，多台单点切换；右侧并列 44pt 信笺与设置圆钮。
- 一级无卡片发丝线直控流：取消二级跳转方块墙，紧凑手绘机型与电量续航下方以 1px 发丝线直接排列五组日常高频控件（听音模式胶囊带与加号、0 至 10 十档刻度消噪滑轨及防风噪胶囊、沉浸音频关闭/静态/动态三段胶囊、多点音源连接/断开胶囊行、均衡器快捷预设胶囊及原位展开三段/五段推子、通栏墨线音量轨），所有高频调节在首屏单次点触或拖动完成，未回包能力整行隐藏。
- 二级偏好收口与防伤耳门禁：机身快捷动作、触摸开关、佩戴感应、对话模式、通话侧音、语音语言、闲置关机、改名、独立开发赞助及协议探测诊断统一归入二级设置页；查找耳机鸣叫执行前弹出未佩戴确认卡。
- 给用户的一封信：白纸单黑线手绘三步插画加右下 10 语种玄墨铅印，首次打开或未连接时直白讲明系统蓝牙配对、纯本地协议直连、零账号零云端、不动耳机原始固件。
- 三端原生形态：iOS 与 Android 采用单屏拇指直控流（iOS 44pt / Android 48dp / Desktop 32pt 热区）配桌面交互小组件与图标快捷操作；macOS 以状态栏 394×548 弹窗（快捷键 `⌥B`）为主入口，辅以 840×624 双栏桌面工作台（左侧 288pt 设备侧栏 + 右侧直控台）。
