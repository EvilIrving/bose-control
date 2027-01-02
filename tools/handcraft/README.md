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

执行 `build_all.py` 或 `build_fonts.py` 时，`multilingual_vocab.py` 会自动扫描 `locales/*.yaml`（10 语种文案目录）、`*.go`、`internal/**/*.go`、`nsgo.yaml`、`docs/**/*.md` 与 `site/**/*.md` 提取全部在用字符，重编统一的 `QuietSketch-Regular.ttf`（400）与 `QuietSketch-Bold.ttf`（700）：

```bash
uv run --with fonttools --with skia-pathops --with brotli --with resvg-py \
  python3 tools/handcraft/build_fonts.py --scan-files locales/*.yaml
```

## 产物目录与覆盖范围

- `assets/handdrawn/fonts/`：
  - `QuietSketch-Regular.ttf` 与 `QuietSketch-Bold.ttf`：合并拉丁扩展、西里尔字母、希腊字母与声学单位、全球商店货币符号，以及简体中文、繁体中文、日语平假名/片假名/汉字、韩语谚文音节的单一字族双字重手绘字体。
- `assets/handdrawn/icons/`：101 枚无文字语言绑定的 `24x24` 纯黑白 `<path>` 手绘微图标，覆盖导航、官方 `AudioModesPrompt` 全部 37 项听音场景枚举、`ActionButtonMode` 快捷动作、音源、媒体播放、左右耳塞方向图形与电池状态。方向性图标自动支持 RTL 镜像。
- `assets/handdrawn/brand/` 与 `devices/`：纯黑白极简侧脸戴耳机主图标、macOS 全尺寸圆角图标集、`18px` / `36px` 状态栏模板图（`MenuBarTemplate.svg`），以及覆盖 `internal/bmap/products_13_4_2.json` 全部 108 个型号的 8 幅纯黑白灰阶手绘硬件插画。
- `assets/handdrawn/letter/`：未连接空状态手绘耳机静置插画（`letter-empty-resting.svg`）。
- 应用内嵌与契约校验：`embed_assets.go` 通过 `//go:embed` 直接将 `fonts/*.ttf`、`icons/*.svg`、`devices/*.svg`、`letter/*.svg` 与 `brand/MenuBarTemplate.svg` 编译进 Go 原生二进制；`assets/handdrawn/web-kit/` 与 `swift-kit/` 作为离线导出包供 `verify_assets.mjs` 契约测试核验全量图标与 108 款型号映射。
