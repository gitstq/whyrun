# 🔍 whyrun · 誰在執行？一路追到底

<p align="center">
  <b>🌐 語言 / Languages：</b>
  <a href="./README.md">简体中文</a> ·
  <a href="./README.zh-TW.md">繁體中文</a> ·
  <a href="./README.en.md">English</a> ·
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <img alt="Go version" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Zero dependencies" src="https://img.shields.io/badge/dependencies-zero-success">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-blue">
  <img alt="License" src="https://img.shields.io/badge/license-MIT-green">
  <a href="https://github.com/gitstq/whyrun/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/gitstq/whyrun?color=orange&label=release"></a>
</p>

> **「這個埠是誰佔用的？這個行程是誰拉起來的？這個檔案被誰鎖住了？」**
> whyrun 是一款跨平台命令列診斷工具，只要一道指令就能把 **連接埠 / PID / 行程名稱 / 被佔用檔案** 追溯回真正的擁有者行程，並重組完整的父行程啟動鏈。單一檔案、零相依、零遙測，下載即用。

---

## 📥 下載預編譯版本（推薦）

前往 [**Releases · v1.0.0**](https://github.com/gitstq/whyrun/releases/tag/v1.0.0) 下載對應平台的壓縮檔，解壓即可執行，**不必安裝 Go、不需要任何執行階段**：

| 系統 | 架構 | 產物 |
| --- | --- | --- |
| Linux | x86_64 / amd64 | `whyrun_1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 / aarch64 | `whyrun_1.0.0_linux_arm64.tar.gz` |
| macOS | Intel (amd64) | `whyrun_1.0.0_darwin_amd64.tar.gz` |
| macOS | Apple Silicon (arm64) | `whyrun_1.0.0_darwin_arm64.tar.gz` |
| Windows | x86_64 | `whyrun_1.0.0_windows_amd64.zip` |
| Windows | ARM64 | `whyrun_1.0.0_windows_arm64.zip` |

每個 Release 都附上 `SHA256SUMS.txt`，下載後可驗證完整性：

```bash
sha256sum -c SHA256SUMS.txt            # Linux / macOS
certutil -hashfile whyrun.exe SHA256   # Windows
```

---

## 🎉 專案介紹

### 解決了什麼痛點？🧐

排查問題時，大家肯定都遇過這些場景：

- 跳出 `address already in use :8080` —— **到底是誰佔了 8080？** 得在 `netstat`、`lsof`、`ps` 之間來回切換，參數還因系統而異；
- 看到陌生的 PID，想知道它的**完整指令、工作目錄、是哪個父行程啟動的、是否跑在容器裡**；
- 某個檔案被佔用而無法刪除，想知道**是哪個行程握著它的控制代碼（handle）**；
- 想快速掌握整台機器的**行程樹結構**。

傳統做法得熟記三套互不相容的指令（Linux 的 `ss`/`lsof`、macOS 的 `lsof`、Windows 的 `netstat -ano` 搭配 `tasklist`），輸出格式分歧、難以寫成腳本。**whyrun 用一致的子指令與一致的 JSON 輸出一次收攏。**

### 差異化亮點 ✨

- 🧊 **真正零相依**：只使用 Go 標準函式庫；Linux 上**直接解析 `/proc`**，連 `lsof`/`netstat` 都不需要，靜態單檔案約 2 MB；
- 🧬 **啟動鏈重組**：不只找到擁有者，還會沿著 PPID 一路回溯到 1 號行程，告訴你「它是被誰、被誰的誰拉起來的」；
- 🐳 **容器感知**：Linux 上透過 cgroup 自動辨識行程是否隸屬 Docker / containerd / Kubernetes Pod，並顯示容器短 ID；
- 🖥️ **一套語法、三大平台**：Linux 走 procfs，macOS/BSD 走 `ps`＋`lsof`，Windows 走 CIM/PowerShell ＋ `netstat -ano`（並以 `tasklist` 備援）；
- 🤖 **對腳本／CI 友善**：所有查詢都支援 `--json`，結束代碼語意穩定（找到＝0／沒找到＝1／用法錯誤＝2／內部錯誤＝3）；
- 🔒 **本機優先、唯讀**：不連網、不回傳、不變更受檢系統的任何狀態，並尊重 `NO_COLOR`。

> 💡 **靈感來源**：產品邏輯受 GitHub Trending 上同類「why is this running」診斷思路啟發，但**全部程式碼從零自研**：procfs 直讀、跨平台抽象層、父行程鏈／行程樹引擎與 JSON 契約皆為獨立設計，未複製任何現有專案的原始碼。

---

## ✨ 核心特性

| 特性 | 說明 |
| --- | --- |
| 🔎 `port` 連接埠溯源 | 輸入埠號，定位監聽／連線它的行程，可用 `--proto tcp\|udp` 過濾，IPv4/IPv6 皆支援 |
| 🪪 `pid` 行程畫像 | 執行檔路徑、完整指令列、工作目錄、擁有者、狀態、啟動時間、監聽埠、容器 ID 一次備齊 |
| 🏷️ `name` 名稱檢索 | 以正規表示式在行程名稱、執行檔路徑、指令列中模糊比對，不分大小寫 |
| 📁 `file` 檔案佔用 | 找出目前握有某個檔案控制代碼的所有行程（Linux 依據 `/proc/PID/fd` 精確比對） |
| 🌳 `tree` 行程樹 | 輸出整機行程樹，或從指定 PID 展開子樹，`--depth` 控制層級 |
| 🔗 父行程鏈 | 每次比對自動附上 `launched by` 啟動鏈，具備環路保護（不會無窮迴圈） |
| 📦 JSON 模式 | 任一子指令加上 `--json` 即輸出結構化結果，方便 `jq` 與自動化管線使用 |
| 🎨 終端體驗 | TTY 自動著色、導管輸出自動關閉顏色、過長指令列智慧截斷 |

---

## 🚀 快速開始

### 環境需求

- **使用預編譯檔**：完全沒有需求，Linux/macOS/Windows 解壓即用；
- **從原始碼建置**：Go 1.22 以上（僅此一項，無需第三方套件）。

### 方式一：直接執行二進位檔

```bash
# Linux / macOS（以 linux-amd64 為例）
tar -xzf whyrun_1.0.0_linux_amd64.tar.gz
cd whyrun_1.0.0_linux_amd64
./whyrun version
./whyrun port 8080
```

```powershell
# Windows：解壓縮 zip 後
whyrun.exe port 8080
```

### 方式二：go install

```bash
go install github.com/gitstq/whyrun@v1.0.0
whyrun port 8080
```

### 方式三：原始碼編譯

```bash
git clone https://github.com/gitstq/whyrun.git
cd whyrun
make build
./dist/whyrun help
```

### 30 秒上手範例

```bash
whyrun port 8080              # 誰佔了 8080？
whyrun port 53 --proto udp    # 只看 UDP
whyrun pid 1234               # PID 1234 是什麼、誰啟動的？
whyrun name nginx             # 找出名稱／指令列含 nginx 的行程
whyrun file /var/log/app.log  # 誰正開著這個檔案？
whyrun tree                   # 整棵行程樹
whyrun tree 1234 --depth 3    # 只看 1234 的子行程，最多 3 層
whyrun port 8080 --json       # 結構化輸出
```

---

## 📖 詳細使用指南

<p align="center">
  <img src="./docs/terminal-demo.svg" alt="whyrun terminal demo" width="760">
</p>

### 1. 連接埠溯源 `port`

```bash
whyrun port <埠號> [--proto tcp|udp] [--json]
```

真實輸出範例：

```text
$ whyrun port 18080
Port 18080 is held by 1 process(es):

PID 4469 · python3
  cmdline:    python3 -m http.server 18080 --bind 127.0.0.1
  exe:        /usr/bin/python3.10
  cwd:        /home/me/demo
  state:      S
  user:       me
  started:    2026-08-31 10:34:49 (3s ago)
  ports:      tcp://127.0.0.1:18080 (LISTEN)
  launched by: 1 systemd → 412 nginx → 3988 bash → 4469 python3
```

### 2. 行程畫像 `pid`

```bash
whyrun pid 4469
whyrun pid 4469 --json | jq '.matches[0].ancestry[].name'
```

欄位說明：`exe` 實際執行檔、`cmdline` 完整啟動參數、`cwd` 目前工作目錄、`state` 核心狀態、`started` 啟動時間與已執行時長、`container` 容器短 ID（若位於容器中）。

### 3. 名稱正規檢索 `name`

```bash
whyrun name 'chrome|firefox'
whyrun name 'java.*jar'
```

### 4. 檔案佔用 `file`

```bash
whyrun file /data/locked.db
```

Linux 上會同時檢查 `/proc/PID/fd`、`exe`、`cwd`、`root`，因此連執行檔本身、工作目錄佔用都能辨識。

### 5. 行程樹 `tree`

```bash
whyrun tree                 # 從所有根行程（含孤兒行程）開始
whyrun tree 1 --depth 2     # 從 PID 1 展開兩層
whyrun tree --json          # 巢狀 JSON 輸出
```

### 6. 自動化：JSON 契約與結束代碼

```bash
# 列出 nginx 監聽的所有埠
whyrun name '^nginx' --json | jq -r '.matches[].process.ports[].local_port'

# 在 CI 中判斷埠是否閒置（被佔用回傳 0，閒置回傳 1）
whyrun port 8080 --json >/dev/null && echo "8080 BUSY" || echo "8080 FREE"
```

| 結束代碼 | 意義 |
| --- | --- |
| `0` | 找到比對 |
| `1` | 沒有比對 |
| `2` | 指令列用法錯誤 |
| `3` | 內部錯誤（例如無法列舉行程） |

### 7. 環境變數

- `NO_COLOR`：設定後強制關閉 ANSI 顏色（輸出至管線／檔案時也會自動關閉）。

### 平台能力對照

| 能力 | Linux | macOS / BSD | Windows |
| --- | --- | --- | --- |
| 行程列舉 / PPID 鏈 | ✅ procfs 直讀 | ✅ `ps` | ✅ CIM（`tasklist` 備援） |
| 連接埠 → 行程 | ✅ procfs 直讀 | ✅ `lsof` | ✅ `netstat -ano` |
| 檔案 → 行程 | ✅ fd 直讀 | ✅ `lsof` | ⚠️ 需先啟用 `openfiles /local on` 並重新開機 |
| 容器 ID 辨識 | ✅ cgroup | — | — |
| 啟動時間 | ✅ btime 精確換算 | ✅ etime 反推 | ✅ CIM CreationDate |

> 🔒 權限說明：一般使用者只能完整讀取**自己名下**行程的 `/proc` 細節；檢視其他使用者行程請使用 `sudo`（Linux/macOS）或以系統管理員身分執行（Windows）。

---

## 💡 設計思路與迭代規劃

### 架構設計 🏗️

```
┌──────────────────────────────────────────────┐
│                  CLI (main.go)               │  子指令分派 / 彩色渲染 / JSON 契約
├──────────────────────────────────────────────┤
│            Engine（跨平台引擎層）             │  快照快取 · 父行程鏈 · 行程樹 · 檢索
├───────────────┬──────────────┬───────────────┤
│ linux/procfs  │ darwin/BSD   │ windows       │
│ 純 /proc 直讀  │ ps + lsof    │ CIM + netstat │
└───────────────┴──────────────┴───────────────┘
```

- **跨平台抽象**：各作業系統以建置標籤實作統一的 `Inspector` 介面，引擎層與渲染層完全不需判斷平台；
- **可測性優先**：所有外部指令輸出（`netstat`/`lsof`/`ps`/CIM CSV）與 `/proc` 文本都先收斂為**純函式解析器**，再以文字夾具進行單元測試，即使 CI 跑不了 Windows/macOS 也能驗證解析正確性；
- **零相依紀律**：僅用標準函式庫，杜絕供應鏈風險，交叉編譯一次成型、靜態連結無 libc 相依（`CGO_ENABLED=0`）。

### 為什麼選 Go？🤔

單一語言即可靜態交叉編譯全部六大目標，標準函式庫足以應付 `/proc` 文本解析，又沒有執行階段安裝負擔——與「下載即用的單檔案診斷工具」目標完美契合。

### 迭代路線圖 🗺️

- [ ] `whyrun top`：輕量級 CPU／記憶體即時排行（唯讀取樣）
- [ ] `--watch` 模式：連接埠／檔案佔用變化時持續輸出事件流
- [ ] 延伸網路連線方向：遠端位址、ESTABLISHED 連線歸屬與彙整
- [ ] Windows 檔案佔用改用 Restart Manager API，免開啟 `openfiles`
- [ ] 容器增強：可選掛載 `docker inspect` 元資訊
- [ ] Shell 自動補齊腳本（bash/zsh/fish/PowerShell）

歡迎到 Issues 提出你最需要的能力！

---

## 📦 打包與部署指南

### 本機一鍵全平台打包

```bash
make release VERSION=v1.0.0
# 等同於
bash build.sh v1.0.0
```

產物輸出於 `dist/`：6 個平台壓縮檔加上 `SHA256SUMS.txt`。腳本會自動注入版本號、提交雜湊與建置時間（`-X main.version=...`）。

### 單獨交叉編譯

```bash
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -o whyrun-linux-arm64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o whyrun-darwin-arm64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o whyrun.exe .
```

### 部署到伺服器

把單一檔案複製到 `/usr/local/bin/` 並 `chmod +x` 即可；也適合放進精簡（distroless）容器映像，在沒有 `lsof` 的環境排障：

```dockerfile
COPY --from=builder /src/whyrun /usr/local/bin/whyrun
```

### 品質守門

```bash
make fmt && make vet && make test && make build
```

---

## 🤝 貢獻指南

歡迎 Issue、PR 與文件翻譯！送出前請先閱讀 [CONTRIBUTING.md](./CONTRIBUTING.md)：

- 提交訊息遵循 Angular 規範：`feat:` / `fix:` / `docs:` / `refactor:` / `test:`；
- **不接受引入第三方 Go 相依的 PR**（如確有必要請先開 Issue 討論）；
- 平台相關程式必須附上文字夾具單元測試；
- 一個 PR 只做一件事。

---

## 📄 開源授權

本專案以 [**MIT License**](./LICENSE) 開源，個人與商業用途皆可自由使用，保留版權聲明即可。

---

<p align="center">如果 whyrun 幫你少記了三套指令，歡迎給顆 ⭐ 鼓勵！</p>
