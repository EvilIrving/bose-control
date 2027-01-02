# Handcraft 纯黑白多语种手绘素材与字体生成工具链

面向 1.0 纯黑白手绘界面的确定性矢量与多国语言字库生成工具，全套产物统一采用黑白墨迹与中性灰阶（零彩色），输出至 `assets/handdrawn/`。

## 一条命令重新生成并校验

```bash
uv run --with fonttools --with skia-pathops --with brotli --with pillow --with resvg-py \
  python3 tools/handcraft/build_all.py

node tools/handcraft/verify_assets.mjs
swiftc -parse assets/handdrawn/swift-kit/HanddrawnAssets.swift
```

## 扫描翻译文件扩充东亚字库

执行 `build_all.py` 时，`multilingual_vocab.py` 会自动扫描 `locales/*.yaml`（10 语种文案目录）、`*.go`、`internal/**/*.go`、`nsgo.yaml`、`docs/**/*.md` 与 `site/**/*.md` 提取全部在用字符。单独重编字体并补充额外语料文件时，可通过 `--scan-files` 传入路径：

```bash
uv run --with fonttools --with skia-pathops --with brotli --with resvg-py \
  python3 tools/handcraft/build_fonts.py --scan-files locales/*.yaml
```

## 产物目录与覆盖范围

- `assets/handdrawn/fonts/`：
  - `QuietSketch-Regular`（400）与 `QuietSketch-Bold`（700）：应用全局唯一内嵌字族 `"Quiet Sketch"`（禁止多字体回退栈，由 `app_test.go` 中的 `TestUnifiedSingleFontFamilyAndFullLocaleCoverage` 逐字符校验），单字重各含 `8,935` 枚字形（同时输出 `.ttf` 与 `.woff2`），统一覆盖泛欧拉丁扩展变音字母、完整西里尔与希腊字母、声学单位与全球商店货币符号、GB2312 一级简体汉字（3,755 字）、Big5 常用繁体与粤语字（2,669 字）、JIS X 0208 常用日文汉字与完整平片假名（2,965 字 + 假名）、KS X 1001 现代韩语谚文音节（2,350 音节）以及仓库全部在用字符。
  - `QuietSketchInk-Regular` 与 `QuietSketchPencil-Regular`：`631` 枚纯自研笔触拉丁/西里尔/希腊/货币符号单脚本字库（墨线与 6B 铅笔双质感）。
  - `QuietSketchCJKInk-Subset` 与 `QuietSketchCJKPencil-Subset`：`8,935` 枚多语种墨线与干铅笔衍生字库（与校样和离线导出工具包保持同步）。
- `assets/handdrawn/icons/`：101 枚无文字语言绑定的 `24x24` 纯黑白 `<path>` 手绘微图标，完整覆盖导航、多语言球体与翻译切换、深浅色切换、官方 `AudioModesPrompt` 全部 37 项听音场景枚举（通过 `enum-icon-maps.json` 一一映射）、`ActionButtonMode` 全部快捷动作、五种音源（蓝牙、LE Audio、Auracast 广播、USB、AUX）、媒体播放控制、左右耳塞方向图形、电池、离线盾牌与固件保护锁。方向性图标自动支持 RTL 镜像。
- `assets/handdrawn/brand/` 与 `devices/`：纯黑白极简侧脸戴耳机主图标、iOS 18 三态图标集、macOS 全尺寸圆角图标集、`18px` / `36px` 状态栏模板图（`MenuBarTemplate.svg`），以及覆盖 `internal/bmap/products_13_4_2.json` 全部 108 个型号的 8 幅纯黑白灰阶手绘硬件插画。
- `assets/handdrawn/components/`、`widgets/` 与 `specimens/`：纯黑白开关、音量轨、11 档消噪刻度轨、3 段与 5 段均衡器、分段选择器、跨语种弹性宽度胶囊、播放与音源栏、底部半屏抽屉、桌面小组件、macOS 菜单栏弹窗矢量母版，以及 8 张高清校样与字形显微镜检视板（`01-specimen-*` 至 `05-specimen-*`、`06-font-microscope-latin-diacritics.png` 至 `08-font-microscope-cjk-kana-hangul.png`）。
- `assets/handdrawn/letter/`：纯黑白《给用户的一封信》四幅配对与离线插画、无语言文字通用纯徽标黑白铅印章（`stamp-black.png` / `stamp-white.png`），以及 `stamps/` 下 10 个核心语种（英、简、繁、日、韩、德、法、西、波、俄）的纯黑墨铅印章。
- 应用内嵌与契约校验：`embed_assets.go` 通过 `//go:embed` 直接将 `fonts/QuietSketch-Regular.ttf`、`fonts/QuietSketch-Bold.ttf`、`icons/*.svg`、`devices/*.svg`、`letter/*.svg`、`letter/stamp-*.png`、`letter/stamps/*.png` 与 `brand/MenuBarTemplate.svg` 编译进 Go 原生二进制；`assets/handdrawn/web-kit/` 与 `swift-kit/` 作为离线导出包供 `verify_assets.mjs` 契约测试核验纯中性灰阶（RGB 通道差 `<= 4`）、统一字库体积、全量图标与 108 款型号映射。
