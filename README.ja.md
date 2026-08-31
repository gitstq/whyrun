# 🔍 whyrun · なぜ動いている？を一瞬で解明

<p align="center">
  <b>🌐 言語 / Languages：</b>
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

> **「このポートを使っているのは誰？ このプロセスを起動したのは何？ このファイルを掴んでいるのは？」**
> whyrun は、**ポート / PID / プロセス名 / 使用中ファイル**を、それを所有するプロセスまで一直線にたどり、親プロセスの起動チェーンまで復元するクロスプラットフォーム CLI です。単一バイナリ・依存ゼロ・テレメトリなしで、ダウンロードしてすぐ使えます。

---

## 📥 ビルド済みバイナリをダウンロード（推奨）

[**Releases · v1.0.0**](https://github.com/gitstq/whyrun/releases/tag/v1.0.0) から対象プラットフォームのアーカイブをダウンロード。Go ツールチェーンもランタイムも不要で、展開するだけで実行できます。

| OS | アーキテクチャ | 成果物 |
| --- | --- | --- |
| Linux | x86_64 / amd64 | `whyrun_1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 / aarch64 | `whyrun_1.0.0_linux_arm64.tar.gz` |
| macOS | Intel (amd64) | `whyrun_1.0.0_darwin_amd64.tar.gz` |
| macOS | Apple Silicon (arm64) | `whyrun_1.0.0_darwin_arm64.tar.gz` |
| Windows | x86_64 | `whyrun_1.0.0_windows_amd64.zip` |
| Windows | ARM64 | `whyrun_1.0.0_windows_arm64.zip` |

各リリースには完全性検証用の `SHA256SUMS.txt` が付属します。

```bash
sha256sum -c SHA256SUMS.txt           # Linux / macOS
certutil -hashfile whyrun.exe SHA256  # Windows
```

---

## 🎉 プロジェクト紹介

### 解決する課題 🧐

開発者なら誰もが経験する場面です：

- `address already in use :8080` —— **8080 を使っているのは一体誰？** `netstat`・`lsof`・`ps` を行き来し、OS ごとにオプションも違う；
- 見慣れない PID の**完全なコマンドライン、作業ディレクトリ、親プロセス、コンテナ内かどうか**を一発で知りたい；
- ファイルがロックされて削除できない、**どのプロセスがハンドルを保持している？**
- マシン全体の**プロセスツリー**を素早く把握したい。

従来は互換性のない三種類のコマンドを覚え、バラバラな出力をパースする必要がありました。**whyrun は統一されたサブコマンドと統一された JSON 契約でこれを一つにまとめます。**

### 差別化ポイント ✨

- 🧊 **真の依存ゼロ**：Go 標準ライブラリのみ使用。Linux では `/proc` を直接読むため `lsof`/`netstat` すら不要。静的バイナリは約 2 MB。
- 🧬 **起動チェーン復元**：所有者を見つけるだけでなく、PPID を PID 1 までたどり「何が何を起動したか」を表示。
- 🐳 **コンテナ認識**：Linux では cgroup から Docker / containerd / Kubernetes 配下かを判定し、コンテナ短縮 ID を表示。
- 🖥️ **同じ構文で 3 OS 対応**：Linux=procfs、macOS/BSD=`ps`+`lsof`、Windows=CIM/PowerShell+`netstat -ano`（`tasklist` フォールバック付き）。
- 🤖 **スクリプト/CI 向け**：全クエリで `--json` をサポート、終了コードは固定（発見=0 / なし=1 / 引数誤り=2 / 内部エラー=3）。
- 🔒 **ローカル・読み取り専用**：ネットワーク呼び出しなし、テレメトリなし、対象システムを変更しません。`NO_COLOR` にも対応。

> 💡 **インスピレーションと独自性**：GitHub Trending にある同種の「why is this running」系ツールの問題意識に着想を得ていますが、コードはすべてゼロから自作しています。procfs リーダー、クロスプラットフォーム抽象、親子チェーン/ツリーエンジン、JSON 契約はすべて独自設計で、既存実装のコピーは含みません。

---

## ✨ 主な機能

| 機能 | 説明 |
| --- | --- |
| 🔎 `port` | ポートを listen/接続しているプロセスを特定。`--proto tcp\|udp` 絞り込み、IPv4/IPv6 対応 |
| 🪪 `pid` | 実行ファイル・コマンドライン・cwd・ユーザー・状態・起動時刻・ソケット・コンテナ ID を一覧 |
| 🏷️ `name` | プロセス名・実行パス・コマンドラインを正規表現で大文字小文字を無視して検索 |
| 📁 `file` | そのパスを開いている全プロセスを特定（Linux は `/proc/PID/fd` を精密照合） |
| 🌳 `tree` | 全体ツリーまたは PID 起点のサブツリーを `--depth` 付きで表示 |
| 🔗 親チェーン | 全結果に `launched by` チェーンを付与。循環しても安全な設計 |
| 📦 JSON 出力 | どのサブコマンドにも `--json` を付けるだけ。`jq` やパイプラインに最適 |
| 🎨 ターミナル UX | TTY で自動着色・パイプ時はプレーン出力・長いコマンドは賢く省略 |

---

## 🚀 クイックスタート

### 要件

- **ビルド済みバイナリ**：要件なし。Linux/macOS/Windows で展開するだけ；
- **ソースからビルド**：Go 1.22 以上（サードパーティ製パッケージは不要）。

### バイナリを使う

```bash
tar -xzf whyrun_1.0.0_linux_amd64.tar.gz
cd whyrun_1.0.0_linux_amd64
./whyrun version
./whyrun port 8080
```

```powershell
# Windows：zip を展開して
whyrun.exe port 8080
```

### go install

```bash
go install github.com/gitstq/whyrun@v1.0.0
whyrun port 8080
```

### ソースから

```bash
git clone https://github.com/gitstq/whyrun.git
cd whyrun
make build
./dist/whyrun help
```

### 30 秒ツアー

```bash
whyrun port 8080              # 8080 の所有者は？
whyrun port 53 --proto udp    # UDP のみ
whyrun pid 1234               # PID 1234 の正体と起動元
whyrun name nginx             # 正規表現でプロセス検索
whyrun file /var/log/app.log  # このファイルを開いているのは？
whyrun tree                   # プロセスツリー全体
whyrun tree 1234 --depth 3    # サブツリーを 3 階層まで
whyrun port 8080 --json       # 構造化出力
```

---

## 📖 詳細な使い方

<p align="center">
  <img src="./docs/terminal-demo.svg" alt="whyrun terminal demo" width="760">
</p>

### 1. ポートをたどる `port`

```bash
whyrun port <ポート> [--proto tcp|udp] [--json]
```

実際の出力例：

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

### 2. PID を調べる `pid`

```bash
whyrun pid 4469
whyrun pid 4469 --json | jq '.matches[0].ancestry[].name'
```

### 3. 名前で探す `name`

```bash
whyrun name 'chrome|firefox'
whyrun name 'java.*jar'
```

### 4. ファイル使用者を探す `file`

```bash
whyrun file /data/locked.db
```

Linux では `/proc/PID/fd`・`exe`・`cwd`・`root` を調べるため、作業ディレクトリや実行ファイル自身の占有も検出できます。

### 5. プロセスツリー `tree`

```bash
whyrun tree
whyrun tree 1 --depth 2
whyrun tree --json
```

### 6. 自動化：JSON 契約と終了コード

```bash
# nginx が listen している全ポート
whyrun name '^nginx' --json | jq -r '.matches[].process.ports[].local_port'

# CI でポート空きを断言（使用中=0、空き=1）
whyrun port 8080 --json >/dev/null && echo "8080 BUSY" || echo "8080 FREE"
```

| 終了コード | 意味 |
| --- | --- |
| `0` | 一致あり |
| `1` | 一致なし |
| `2` | 引数の使い方エラー |
| `3` | 内部エラー |

### 7. 環境変数

- `NO_COLOR`：ANSI カラーを強制無効化（パイプ出力時も自動で無効になります）。

### プラットフォーム対応表

| 機能 | Linux | macOS / BSD | Windows |
| --- | --- | --- | --- |
| プロセス列挙 / PPID チェーン | ✅ procfs 直接読取 | ✅ `ps` | ✅ CIM（`tasklist` 代替あり） |
| ポート → プロセス | ✅ procfs 直接読取 | ✅ `lsof` | ✅ `netstat -ano` |
| ファイル → プロセス | ✅ fd 走査 | ✅ `lsof` | ⚠️ 要 `openfiles /local on` と再起動 |
| コンテナ ID | ✅ cgroup | — | — |
| 起動時刻 | ✅ btime 換算 | ✅ etime 換算 | ✅ CIM CreationDate |

> 🔒 一般ユーザーが読める `/proc` 詳細は自身のプロセスに限られます。他ユーザーのプロセスを調べるには `sudo`（Linux/macOS）または管理者権限シェル（Windows）を使ってください。

---

## 💡 設計思想とロードマップ

### アーキテクチャ 🏗️

```
┌──────────────────────────────────────────────┐
│                  CLI (main.go)               │  サブコマンド分派 / 描画 / JSON
├──────────────────────────────────────────────┤
│           Engine（OS 非依存エンジン）         │  スナップショット · 親チェーン · ツリー · 検索
├───────────────┬──────────────┬───────────────┤
│ linux/procfs  │ darwin/BSD   │ windows       │
│ /proc 直読    │ ps + lsof    │ CIM + netstat │
└───────────────┴──────────────┴───────────────┘
```

- 各 OS はビルドタグで分離された共通 `Inspector` インターフェースを実装し、エンジンと描画は OS を意識しません。
- 外部コマンド出力（`netstat`/`lsof`/`ps`/CIM CSV）と `/proc` のパーサはすべて**純粋関数**として実装し、キャプチャしたテキスト fixture で単体テスト。CI で Windows/macOS を実行できなくても解析ロジックを検証できます。
- 標準ライブラリのみによりサプライチェーンリスクを排除し、`CGO_ENABLED=0` で静的クロスコンパイルできます。

### なぜ Go か？ 🤔

1 言語で 6 ターゲットを静的クロスコンパイルでき、標準ライブラリだけで `/proc` 解析を完結でき、ランタイム導入も不要——「ダウンロードしてすぐ使う診断バイナリ」に最適です。

### ロードマップ 🗺️

- [ ] `whyrun top`：読み取り専用サンプリングによる CPU/メモリ軽量ランキング
- [ ] `--watch`：ポート/ファイル占有の変化をイベントストリームで表示
- [ ] リモートアドレス・ESTABLISHED 接続の帰属表示と集計
- [ ] Windows のファイル占有を Restart Manager API で実装（`openfiles` 不要）
- [ ] 任意オプションで `docker inspect` 情報を補強
- [ ] シェル補完（bash/zsh/fish/PowerShell）

---

## 📦 ビルドとデプロイ

### 一括リリースビルド

```bash
make release VERSION=v1.0.0
# または
bash build.sh v1.0.0
```

`dist/` に 6 アーカイブと `SHA256SUMS.txt` を出力。バージョン・コミット・ビルド時刻は `-ldflags -X` で埋め込みます。

### 個別クロスコンパイル

```bash
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -o whyrun-linux-arm64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o whyrun-darwin-arm64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o whyrun.exe .
```

### サーバー / コンテナへの配置

1 ファイルを `/usr/local/bin/` にコピーして `chmod +x` するだけ。`lsof` が同梱されない distroless イメージのトラブルシュートにも便利です。

```dockerfile
COPY --from=builder /src/whyrun /usr/local/bin/whyrun
```

### 品質ゲート

```bash
make fmt && make vet && make test && make build
```

---

## 🤝 コントリビュート

Issue・PR・ドキュメント翻訳を歓迎します。まずは [CONTRIBUTING.md](./CONTRIBUTING.md) をお読みください。

- コミットメッセージは Angular 規約（`feat:` / `fix:` / `docs:` / `refactor:` / `test:`）に従います；
- **サードパーティ Go 依存を追加する PR は受け付けていません**（不可避なら先に Issue でご相談を）；
- プラットフォーム固有コードには fixture ベースのパーサ単体テストが必要です；
- PR は論理変更 1 つに絞ってください。

---

## 📄 ライセンス

[**MIT License**](./LICENSE) のもとで公開。個人・商用を問わず自由に使えます。著作権表示を残してください。

---

<p align="center">3 種類のコマンドを覚える手間が減ったら、ぜひ ⭐ をお願いします！</p>
