#!/usr/bin/env python3
"""Authoritative multilingual character sets & localized UI/Letter/Widget preview strings
across 20+ global languages for Connector for Bose 1.0.
"""

from __future__ import annotations

import re
import unicodedata
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO_ROOT = HERE.parents[1]

# 1. Complete Pan-European Latin (ASCII + Latin-1 Supplement + Latin Extended-A + key Extended-B + Vietnamese)
def build_pan_european_latin_charset() -> list[str]:
    cps: set[int] = set()
    # Basic Printable ASCII
    for cp in range(0x0020, 0x007F):
        cps.add(cp)
    # Latin-1 Supplement (printable symbols + Western European letters)
    for cp in range(0x00A1, 0x0100):
        if cp != 0x00AD:  # skip soft hyphen
            cps.add(cp)
    # Latin Extended-A (Polish, Czech, Turkish, Baltic, Croatian, Hungarian, Romanian, Dutch, French, etc.)
    for cp in range(0x0100, 0x0180):
        if cp != 0x0149:  # skip deprecated 'n
            cps.add(cp)
    # Essential Latin Extended-B & German Capital Sharp S & Romanian comma-below & Vietnamese Horn
    extra_latin = "ƠơƯưȘșȚțǺǻǼǽǾǿẞƒ"
    for ch in extra_latin:
        cps.add(ord(ch))
    # Full Vietnamese precomposed vowels (U+1EA0..U+1EF9)
    for cp in range(0x1EA0, 0x1EFA):
        cps.add(cp)
    return [chr(cp) for cp in sorted(cps)]


# 2. Complete Cyrillic (Russian, Ukrainian, Belarusian, Bulgarian, Serbian)
def build_cyrillic_charset() -> list[str]:
    chars = (
        "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ"
        "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"
        "ІіЇїЄєҐґЎўЂђЈјЉљЊњЋћЏџ"
    )
    return list(dict.fromkeys(chars))


# 3. Complete Modern Greek + Acoustic/Scientific Units (Ω, μ, Δ, π)
def build_greek_charset() -> list[str]:
    chars = (
        "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩ"
        "αβγδεζηθικλμνξοπρςστυφχψω"
        "ΆΈΉΊΌΎΏάέήίόύώϊϋΐΰ"
    )
    return list(dict.fromkeys(chars))


# 4. Global Currencies, macOS/iOS Shortcut Keys, Typography, Math & UI Symbols
GLOBAL_SYMBOLS = list(dict.fromkeys(
    "€£¥₩₽₺₹₴₫¢$"
    "°·•…⋯–—‘’“”„‚«»‹›¿¡§№‰±×÷≠≤≥"
    "⌘⌥⇧⌃⌫⏎⎋●○◆◇▪▫★☆✓✔✕✖→←↑↓↔⇄※℃℉∞"
))


# 5. Complete Japanese Hiragana + Katakana + CJK Iteration & Punctuation Symbols
def build_japanese_kana_charset() -> list[str]:
    cps: list[int] = []
    # Hiragana U+3041..U+3096
    cps.extend(range(0x3041, 0x3097))
    # Katakana U+30A1..U+30FA + prolonged sound mark ー (U+30FC) + middle dot ・ (U+30FB)
    cps.extend(range(0x30A1, 0x30FD))
    extra = "々〇、。「」『』（）【】《》〈〉〔〕〜～・ー！？：；，．／＋－＝％＆＃＠＊"
    for ch in extra:
        cps.append(ord(ch))
    return [chr(cp) for cp in dict.fromkeys(cps)]


# 6. Real Localized UI / Widget / Letter-to-Users / Audio-Mode Strings Across 18 Languages
LOCALIZED_SHOWCASE: dict[str, dict[str, str]] = {
    "en": {
        "lang_name": "English",
        "letter_title": "A Letter to Listeners",
        "tagline": "Local Bluetooth · No Cloud · Firmware Untouched",
        "quiet": "Quiet",
        "aware": "Aware",
        "immersion": "Immersion",
        "anc": "Noise Control",
        "eq": "Equalizer",
        "multipoint": "Multipoint",
        "connected": "Connected",
    },
    "zh-Hans": {
        "lang_name": "简体中文",
        "letter_title": "给用户的一封信",
        "tagline": "纯本地蓝牙直连 · 不连云端 · 固件原样保留",
        "quiet": "安静",
        "aware": "感知外界",
        "immersion": "沉浸音频",
        "anc": "噪音控制",
        "eq": "平衡器",
        "multipoint": "多点连接",
        "connected": "已连接",
    },
    "zh-Hant": {
        "lang_name": "繁體中文 / 廣東話",
        "letter_title": "給用戶的一封信",
        "tagline": "純本地藍牙直連 · 不連雲端 · 韌體原樣保留",
        "quiet": "安靜",
        "aware": "感知外界",
        "immersion": "沉浸音訊",
        "anc": "噪音控制",
        "eq": "等化器",
        "multipoint": "多點連接",
        "connected": "已連線",
    },
    "ja": {
        "lang_name": "日本語",
        "letter_title": "リスナーの皆さまへの手紙",
        "tagline": "完全ローカル接続 · クラウド不要 · ファーム更新強制なし",
        "quiet": "クワイエット",
        "aware": "外音取り込み",
        "immersion": "イマージョン",
        "anc": "ノイズキャンセリング",
        "eq": "イコライザー",
        "multipoint": "マルチポイント接続",
        "connected": "接続済み",
    },
    "ko": {
        "lang_name": "한국어",
        "letter_title": "사용자에게 드리는 편지",
        "tagline": "순수 로컬 블루투스 · 클라우드 없음 · 펌웨어 원본 보존",
        "quiet": "조용함",
        "aware": "주변음 허용",
        "immersion": "몰입형 오디오",
        "anc": "노이즈 캔슬링",
        "eq": "이퀄라이저",
        "multipoint": "멀티포인트 연결",
        "connected": "연결됨",
    },
    "de": {
        "lang_name": "Deutsch",
        "letter_title": "Ein Brief an unsere Hörer",
        "tagline": "Rein lokal per Bluetooth · Keine Cloud · Firmware bleibt",
        "quiet": "Leise",
        "aware": "Transparenz",
        "immersion": "Immersion",
        "anc": "Geräuschunterdrückung",
        "eq": "Equalizer",
        "multipoint": "Mehrpunktverbindung",
        "connected": "Verbunden",
    },
    "fr": {
        "lang_name": "Français",
        "letter_title": "Lettre aux utilisateurs",
        "tagline": "Bluetooth local · Sans compte ni cloud · Micrologiciel intact",
        "quiet": "Silencieux",
        "aware": "Transparence",
        "immersion": "Immersion",
        "anc": "Réduction de bruit",
        "eq": "Égaliseur",
        "multipoint": "Connexion multipoint",
        "connected": "Connecté",
    },
    "es": {
        "lang_name": "Español",
        "letter_title": "Carta para quienes escuchan",
        "tagline": "Bluetooth local · Sin nube ni cuenta · Firmware intacto",
        "quiet": "Silencio",
        "aware": "Modo alerta",
        "immersion": "Inmersión",
        "anc": "Cancelación de ruido",
        "eq": "Ecualizador",
        "multipoint": "Conexión multipunto",
        "connected": "Conectado",
    },
    "it": {
        "lang_name": "Italiano",
        "letter_title": "Lettera agli ascoltatori",
        "tagline": "Bluetooth locale · Nessun cloud · Firmware invariato",
        "quiet": "Quiete",
        "aware": "Trasparenza",
        "immersion": "Immersione",
        "anc": "Cancellazione del rumore",
        "eq": "Equalizzatore",
        "multipoint": "Connessione multipunto",
        "connected": "Connesso",
    },
    "pt": {
        "lang_name": "Português",
        "letter_title": "Carta aos ouvintes",
        "tagline": "Bluetooth local · Sem nuvem ou conta · Firmware preservado",
        "quiet": "Silêncio",
        "aware": "Ambiente",
        "immersion": "Imersão",
        "anc": "Cancelamento de ruído",
        "eq": "Equalizador",
        "multipoint": "Conexão multiponto",
        "connected": "Conectado",
    },
    "pl": {
        "lang_name": "Polski",
        "letter_title": "List do słuchaczy",
        "tagline": "Lokalny Bluetooth · Bez chmury i konta · Oryginalny firmware",
        "quiet": "Cisza",
        "aware": "Świadomość",
        "immersion": "Imersja",
        "anc": "Redukcja hałasu",
        "eq": "Korektor dźwięku",
        "multipoint": "Połączenie wielopunktowe",
        "connected": "Połączono",
    },
    "nl": {
        "lang_name": "Nederlands",
        "letter_title": "Brief aan luisteraars",
        "tagline": "Lokaal via Bluetooth · Geen cloud · Firmware blijft behouden",
        "quiet": "Stil",
        "aware": "Omgeving",
        "immersion": "Immersie",
        "anc": "Ruisonderdrukking",
        "eq": "Equalizer",
        "multipoint": "Multipoint-verbinding",
        "connected": "Verbonden",
    },
    "tr": {
        "lang_name": "Türkçe",
        "letter_title": "Dinleyicilere Mektup",
        "tagline": "Yerel Bluetooth · Bulut yok · Yazılım olduğu gibi kalır",
        "quiet": "Sessiz",
        "aware": "Farkındalık",
        "immersion": "Sürükleyici Ses",
        "anc": "Gürültü Engelleme",
        "eq": "Ekolayzır",
        "multipoint": "Çoklu Bağlantı",
        "connected": "Bağlı",
    },
    "ru": {
        "lang_name": "Русский",
        "letter_title": "Письмо слушателям",
        "tagline": "Прямой Bluetooth · Без облака и входа · Прошивка не тронута",
        "quiet": "Тишина",
        "aware": "Прозрачность",
        "immersion": "Погружение",
        "anc": "Шумоподавление",
        "eq": "Эквалайзер",
        "multipoint": "Мультипоинт",
        "connected": "Подключено",
    },
    "uk": {
        "lang_name": "Українська",
        "letter_title": "Лист до слухачів",
        "tagline": "Локальний Bluetooth · Без хмари · Прошивка збережена",
        "quiet": "Тиша",
        "aware": "Прозорість",
        "immersion": "Занурення",
        "anc": "Шумозаглушення",
        "eq": "Еквалайзер",
        "multipoint": "Мультипоінт",
        "connected": "Підключено",
    },
    "cs": {
        "lang_name": "Čeština",
        "letter_title": "Dopis posluchačům",
        "tagline": "Místní Bluetooth · Bez cloudu · Původní firmware zachován",
        "quiet": "Ticho",
        "aware": "Příposlech",
        "immersion": "Prostorový zvuk",
        "anc": "Potlačení hluku",
        "eq": "Ekvalizér",
        "multipoint": "Vícebodové připojení",
        "connected": "Připojeno",
    },
    "sv": {
        "lang_name": "Svenska / Nordiska",
        "letter_title": "Brev till lyssnare · Støjreduktion",
        "tagline": "Lokal Bluetooth · Utan moln · Orörd firmware · ÆØÅ",
        "quiet": "Tyst",
        "aware": "Medveten",
        "immersion": "Rumsligt ljud",
        "anc": "Brusreducering",
        "eq": "Equalizer",
        "multipoint": "Flerpunktsanslutning",
        "connected": "Ansluten",
    },
    "el": {
        "lang_name": "Ελληνικά",
        "letter_title": "Γράμμα στους ακροατές",
        "tagline": "Τοπικό Bluetooth · Χωρίς νέφος · Ακέραιο υλικολογισμικό",
        "quiet": "Ησυχία",
        "aware": "Επίγνωση",
        "immersion": "Εμβύθιση",
        "anc": "Ακύρωση θορύβου",
        "eq": "Ισοσταθμιστής",
        "multipoint": "Πολλαπλή σύνδεση",
        "connected": "Συνδέθηκε",
    },
    "vi": {
        "lang_name": "Tiếng Việt",
        "letter_title": "Thư gửi người nghe",
        "tagline": "Bluetooth cục bộ · Không đám mây · Giữ nguyên phần sụn",
        "quiet": "Yên tĩnh",
        "aware": "Xuyên âm",
        "immersion": "Âm thanh nổi",
        "anc": "Chống ồn chủ động",
        "eq": "Bộ chỉnh âm",
        "multipoint": "Kết nối đa điểm",
        "connected": "Đã kết nối",
    },
}


# Comprehensive Simplified Chinese + Traditional Chinese + Japanese Kanji + Korean Hangul UI/Audio Corpus
EAST_ASIAN_CORPUS = """
给用户的一封信致每一位戴上耳机的朋友你好谢谢支持独立纯本地蓝牙直连工具
不登录账号不联网不连厂商云端固件原样保留拒绝强制升级更新无广告无追踪
先在手机或电脑系统设置蓝牙里完成配对回到应用点击连接即可调节全部参数
安静感知外界通透沉浸式音频音效静态动态关闭影院通勤专注主页音乐室外休息跑步散步工作锻炼日常飞行办公
机场驾驶训练健身房徒步对话通话耳语助听学习播客有声书平静睡眠冥想瑜伽立体声舒适遮蔽
模式新建自定义模式收藏重命名删除保存完成取消编辑当前已选择未选择
噪音控制消噪级别档位高中低风噪滤除记住上次设置收藏夹降噪与环境声对话模式
平衡器均衡器低音低中频中音高中心高音增强减弱原声明亮经典电子嘻哈器乐爵士电影播客流行人声默认重置分贝五段三段
音频源多点连接同时连两台设备切换配对的设备添加新设备已连接未连接断开移除历史记录流来自有线输入低功耗广播
快捷方式长按右耳罩音量条触摸控制表面启用停用循环浏览访问语音助手听到电池电量切换蓝牙按键动作双击三击滑动
自助语音通话侧音佩戴时检测传感器自动播放暂停自动接听电话自动通透密封测试佩戴引导摘下暂停
语音提示语言普通话粤语英语日语韩语德语法语西班牙语意大利语葡萄牙语俄语波兰语荷兰语土耳其语瑞典语丹麦语挪威语芬兰语希腊语越南语
待机计时器运动检测自动关机分钟小时从不上一曲下一曲播放暂停关机进入配对再按一次
查找我的耳机鸣叫响铃渐强校准抬头正视保持不动
电量左耳右耳充电盒充电中未充电剩余时间蓝牙经典低功耗序列号固件版本硬件版本原始名称生产日期产品标识技术信息诊断导出日志分享
关于设置产品名称子型号型号品牌产品提示常见问答支持恢复购买买断永久会员有效赞助开发者等待批准以后再说未知
桌面小组件控制中心锁屏快捷操作菜单栏弹窗干净利落白纸黑线手绘拙趣戴上就安静
头戴耳机入耳耳塞开放式耳夹音频眼镜太阳镜颈挂便携音箱与家用音箱家庭影院条形音箱经典旗舰一体钢弓
喜茶风单线墨迹主标题模式卡组件字干铅笔草稿双线肌理宣发眉题空状态一杯茶四步挤墨铅印章印泥朱玄墨粉白全球多语种字库
零一二三四五六七八九十百千万上下左右内外大小多少快慢好新旧真假开关启停高低强弱深浅冷暖亮暗黑白红绿蓝灰

給用戶的一封信致每一位戴上耳機的朋友你好謝謝支持獨立純本地藍牙直連工具廣東話繁體中文臺灣香港
不登入帳號不聯網不連廠商雲端韌體原樣保留拒絕強制升級更新無廣告無追蹤
先在手機或電腦系統設定藍牙裡完成配對回到應用點擊連線即可調節全部參數
安靜感知外界環境音通透沉浸式音訊靜態動態關閉劇院通勤專注首頁音樂戶外休息跑步散步工作鍛鍊飛行機場駕駛健身徒步對話通話耳語學習有聲書睡眠冥想立體聲
模式新增自訂模式收藏重新命名刪除儲存完成取消編輯目前已選擇未選擇
噪音控制消噪等級檔位高中低風噪濾除記住上次設定對話模式等化器平衡器低音中音高音增強減弱原聲經典電子爵士電影播客流行人聲預設重置
音訊來源多點連接同時連兩台裝置切換已配對裝置新增裝置已連線未連線中斷連線移除歷史記錄串流來自
捷徑長按右耳罩音量條觸控表面啟用停用循環瀏覽語音助理聽到電池電量切換藍牙連按兩下滑動
自聲通話側音佩戴偵測感測器自動播放暫停自動接聽電話自動通透耳塞密封測試佩戴引導
語音提示語言待機計時器自動關機分鐘小時永不尋找我的耳機鳴叫響鈴校準抬頭正視保持不動
電量左耳右耳充電盒充電中剩餘時間序號韌體版本硬體版本原始名稱製造日期產品資訊技術資訊診斷匯出日誌
關於設定常見問答支援恢復購買買斷贊助開發者桌面小工具控制中心鎖定畫面選單列彈窗頭戴耳機入耳耳塞開放式耳夾音訊眼鏡頸掛便攜喇叭

リスナーの皆さまへの手紙ユーザーへの手紙独立ローカル接続専用ツールアカウント登録不要通信なしクラウド不要
ファームウェアそのまま維持強制アップデートなし広告なし追跡なし完全ローカル更新強制なし
先にスマホやパソコンのシステム設定でペアリングしてからアプリで接続してください
静寂外音取り込み外音取込空間オーディオ空間音響同時接続静止移動オフシネマ通勤集中自宅音楽屋外休憩ランニングウォーキング仕事ワークアウト飛行機空港運転ジム登山会話通話ささやき学習ポッドキャスト睡眠瞑想ヨガステレオ
モード新規カスタムお気に入り名前変更削除保存完了キャンセル編集選択中未選択
ノイズキャンセリング消音レベル強中弱風切り音低減前回の設定を記憶会話モード
イコライザー低音中低音中音中高音高音ブーストカット原音クラシックジャズ映画ボーカルリセット
オーディオソースマルチポイント接続台のデバイス同時接続切り替え接続済み未接続切断解除追加履歴再生元
ショートカット長押しタッチコントロール有効無効音声アシスタントバッテリー残量読み上げ
セルフボイスサイドトーン装着検出自動再生一時停止自動応答自動外音取り込みフィットテスト
音声ガイド言語スリープタイマー自動電源オフ分時間なしイヤホンを探す鳴らすキャリブレーション正面を向く
バッテリー左右充電ケース充電中残り時間シリアル番号製品情報設定サポート購入を復元買い切りウィジェットコントロールセンターメニューバーヘッドホンイヤホンオープンイヤースピーカー

사용자에게드리는편지리스너에게보내는편지독립순수로컬블루투스연결도구계정로그인없음인터넷클라우드연결없음
펌웨어원본안전보존강제업데이트없음광고추적없음먼저휴대폰이나컴퓨터시스템블루투스설정에서페어링한뒤연결하세요
조용함주변음허용몰입형오디오공간음향정지동적꺼짐시네마출퇴근집중홈음악야외휴식달리기산책업무운동비행기공항운전헬스장등산대화통화속삭임학습팟캐스트오디오북평온수면명상요가스테레오
모드새모드사용자지정즐겨찾기이름변경삭제저장완료취소편집선택됨선택안됨
노이즈캔슬링소음제어단계높음중간낮음바람소리차단이전설정기억대화모드
이퀄라이저균형기저음중저음중음중고음고음강조감소원음클래식재즈영화보컬초기화데시벨
오디오소스멀티포인트연결두기기동시연결전환페어링된기기새기기추가연결됨연결안됨연결해제제거기록스트리밍
단축키길게누르기터치컨트롤활성화비활성화음성비서배터리잔량안내두번탭세번탭스와이프
셀프보이스사이드톤착용감지자동재생일시정지자동통화응답자동투명모드이어팁밀착테스트
음성안내언어대기타이머자동전원꺼짐분시간안함내이어버드찾기벨소리보정정면응시
배터리왼쪽오른쪽충전케이스충전중남은시간일련번호펌웨어버전하드웨어원래이름제조일자제품정보기술정보진단로그내보내기
정보설정자주묻는질문지원구매복원평생소장후원위젯제어센터잠금화면메뉴막대헤드폰이어버드오픈이어스피커찻잔
"""


def collect_repo_labels_chars() -> str:
    """Dynamically scan ALL live app files (locales/*.yaml, *.go, internal/**/*.go, nsgo.yaml, docs, site)
    so 100% of every character used anywhere in the product is guaranteed in our unified font!
    """
    scan_paths: list[Path] = []
    for pattern in (
        "locales/*.yaml",
        "locales/*.go",
        "*.go",
        "internal/**/*.go",
        "nsgo.yaml",
        "design.md",
        "README.md",
        "README_en.md",
        "docs/**/*.md",
        "docs/**/*.json",
        "site/**/*.md",
        "site/**/*.html",
        "web/*.js",
    ):
        scan_paths.extend(sorted(REPO_ROOT.glob(pattern)))

    chunks: list[str] = []
    for p in scan_paths:
        if p.is_file():
            try:
                chunks.append(p.read_text("utf-8"))
            except Exception:
                pass
    return "".join(chunks)


def build_standard_cjk_hangul_blocks() -> list[str]:
    """Build standard daily East Asian tables directly from Python C stdlib codecs:
    - GB2312 Level-1 (all 3,755 common Simplified Chinese characters)
    - Big5 Level-1 top block (2,669 common Traditional Chinese & HK Cantonese characters)
    - JIS X 0208 Level-1 (2,965 common Japanese Joyo/UI Kanji)
    - KS X 1001 Hangul (all 2,350 modern Korean Hangul syllables — 99.9% daily Korean coverage)
    """
    chars: list[str] = []
    # 1. GB2312 Level-1 (rows 16..55 -> 0xB0..0xD7)
    for r in range(0xB0, 0xD8):
        for c in range(0xA1, 0xFF):
            try:
                chars.append(bytes([r, c]).decode("gb2312"))
            except Exception:
                pass
    # 2. Big5 Level-1 high-frequency Traditional Chinese (0xA4..0xB4)
    big5_cols = list(range(0x40, 0x7F)) + list(range(0xA1, 0xFF))
    for r in range(0xA4, 0xB5):
        for c in big5_cols:
            try:
                chars.append(bytes([r, c]).decode("big5"))
            except Exception:
                pass
    # 3. JIS X 0208 Level-1 Japanese Kanji (0xB0..0xCF)
    for r in range(0xB0, 0xD0):
        for c in range(0xA1, 0xFF):
            try:
                chars.append(bytes([r, c]).decode("euc_jp"))
            except Exception:
                pass
    # 4. KS X 1001 Complete 2,350 Modern Korean Hangul Syllables (0xB0..0xC8)
    for r in range(0xB0, 0xC9):
        for c in range(0xA1, 0xFF):
            try:
                ch = bytes([r, c]).decode("euc_kr")
                if 0xAC00 <= ord(ch) <= 0xD7A3:
                    chars.append(ch)
            except Exception:
                pass
    return chars


def build_complete_east_asian_charset() -> list[str]:
    """Return deduplicated list of all CJK (Hans + Hant + Kanji) + Japanese Kana + Korean Hangul + live repo chars."""
    pool: list[str] = []
    pool.extend(list(collect_repo_labels_chars()))
    pool.extend(build_japanese_kana_charset())
    for locale_dict in LOCALIZED_SHOWCASE.values():
        for val in locale_dict.values():
            pool.extend(list(val))
    pool.extend(list(EAST_ASIAN_CORPUS))
    pool.extend(build_standard_cjk_hangul_blocks())

    out: list[str] = []
    seen: set[int] = set()
    for ch in pool:
        cp = ord(ch)
        if cp <= 0x007E or ch in "\n\r\t" or unicodedata.category(ch).startswith("C"):
            continue
        nfc = unicodedata.normalize("NFC", ch)
        for c in nfc:
            oc = ord(c)
            if oc > 0x007E and oc not in seen and not unicodedata.category(c).startswith("C"):
                seen.add(oc)
                out.append(c)
    return out
