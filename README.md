# 🔍 whyrun · 谁在运行？一查到底

<p align="center">
  <b>🌐 语言 / Languages：</b>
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

> **「这个端口是谁占的？这个进程是谁拉起来的？这个文件被谁锁着？」**
> whyrun 是一个跨平台命令行诊断工具，一条命令把 **端口 / PID / 进程名 / 被占用文件** 追溯到真正的属主进程，并还原它的完整父进程启动链。单文件、零依赖、零遥测，下载即用。

---

## 📥 下载预编译版本（推荐）

前往 [**Releases · v1.0.0**](https://github.com/gitstq/whyrun/releases/tag/v1.0.0) 下载对应平台的压缩包，解压后直接运行，**无需安装 Go、无需任何运行时**：

| 系统 | 架构 | 产物 |
| --- | --- | --- |
| Linux | x86_64 / amd64 | `whyrun_1.0.0_linux_amd64.tar.gz` |
| Linux | ARM64 / aarch64 | `whyrun_1.0.0_linux_arm64.tar.gz` |
| macOS | Intel (amd64) | `whyrun_1.0.0_darwin_amd64.tar.gz` |
| macOS | Apple Silicon (arm64) | `whyrun_1.0.0_darwin_arm64.tar.gz` |
| Windows | x86_64 | `whyrun_1.0.0_windows_amd64.zip` |
| Windows | ARM64 | `whyrun_1.0.0_windows_arm64.zip` |

每个 Release 均附带 `SHA256SUMS.txt`，下载后可校验完整性：

```bash
sha256sum -c SHA256SUMS.txt       # Linux / macOS
certutil -hashfile whyrun.exe SHA256   # Windows PowerShell/CMD
```

---

## 🎉 项目介绍

### 它解决什么痛点？🧐

排查线上问题、做本地开发时，几乎每个人都遇到过这些场景：

- `address already in use :8080` —— **到底是谁占了 8080？** 要在 `netstat`、`lsof`、`ps` 之间反复横跳，参数还因系统而异；
- 看到一个陌生进程 PID，想知道**它的完整命令、工作目录、是谁（哪个父进程）启动的、是不是跑在容器里**；
- 某个文件/日志被占用无法删除，想知道**哪个进程正持有它的句柄**；
- 想快速看清整台机器的**进程树结构**。

传统做法要记住三套互不兼容的命令（Linux 的 `ss`/`lsof`、macOS 的 `lsof`、Windows 的 `netstat -ano` + `tasklist`），输出格式各异、难以脚本化。**whyrun 用统一的子命令和统一的 JSON 输出把它们全部收口。**

### 差异化亮点 ✨

- 🧊 **真正的零依赖**：仅使用 Go 标准库；Linux 下**直接解析 `/proc`**，连 `lsof`/`netstat` 都不需要，静态单二进制约 2 MB；
- 🧬 **启动链还原**：不只是找到属主，还沿 PPID 一路回溯到 1 号进程，告诉你「它是被谁、被谁的谁拉起来的」；
- 🐳 **容器感知**：Linux 下通过 cgroup 自动识别进程是否属于 Docker / containerd / Kubernetes Pod，并给出容器短 ID；
- 🖥️ **一份命令，三大平台**：Linux 走 procfs，macOS/BSD 走 `ps`+`lsof`，Windows 走 CIM/PowerShell + `netstat -ano`（并提供 `tasklist` 兜底）；
- 🤖 **对脚本/CI 友好**：所有查询都支持 `--json`，退出码语义稳定（找到=0 / 未找到=1 / 用法错误=2 / 内部错误=3）；
- 🔒 **本地优先、只读**：不联网、不上报、不修改被检查系统的任何状态，尊重 `NO_COLOR`。

> 💡 **灵感来源**：本项目的产品逻辑受 GitHub Trending 上同类「why is this running」诊断思路启发，但**全部代码从零自研**：独立设计了 procfs 直读、跨平台抽象层、父进程链/进程树引擎与 JSON 契约，未复制任何现有项目的源码。

---

## ✨ 核心特性

| 特性 | 说明 |
| --- | --- |
| 🔎 `port` 端口溯源 | 输入端口号，定位监听/连接它的进程，支持 `--proto tcp\|udp` 过滤，IPv4/IPv6 均可 |
| 🪪 `pid` 进程画像 | 可执行文件路径、完整命令行、工作目录、属主、状态、启动时间、监听端口、容器 ID 一次给全 |
| 🏷️ `name` 名称检索 | 用正则在进程名、可执行路径、命令行中模糊匹配，大小写不敏感 |
| 📁 `file` 文件占用 | 找出当前正持有某个文件/路径句柄的所有进程（Linux 基于 `/proc/PID/fd` 精确匹配） |
| 🌳 `tree` 进程树 | 输出整机进程树，或从指定 PID 展开子树，`--depth` 控制层级 |
| 🔗 父进程链 | 每次匹配自动附带 `launched by` 启动链，环安全（不会死循环） |
| 📦 JSON 模式 | 任意子命令加 `--json` 即输出结构化结果，方便 `jq` 与自动化流水线消费 |
| 🎨 终端体验 | TTY 自动着色、管道自动关闭颜色、长命令行智能截断 |

---

## 🚀 快速开始

### 环境要求

- **使用预编译二进制**：无任何要求，Linux/macOS/Windows 均可，解压即用；
- **从源码构建**：Go 1.22+（仅此一项，无需第三方包）。

### 方式一：二进制直跑

```bash
# Linux / macOS（以 linux-amd64 为例）
tar -xzf whyrun_1.0.0_linux_amd64.tar.gz
cd whyrun_1.0.0_linux_amd64
./whyrun version
./whyrun port 8080
```

```powershell
# Windows：解压 zip 后
whyrun.exe port 8080
```

### 方式二：go install

```bash
go install github.com/gitstq/whyrun@v1.0.0
whyrun port 8080
```

### 方式三：源码编译

```bash
git clone https://github.com/gitstq/whyrun.git
cd whyrun
make build        # 产出 dist/whyrun
./dist/whyrun help
```

### 30 秒上手示例

```bash
whyrun port 8080              # 谁占了 8080？
whyrun port 53 --proto udp    # 只看 UDP
whyrun pid 1234               # PID 1234 是什么、谁启动的？
whyrun name nginx             # 找所有名字/命令行含 nginx 的进程
whyrun file /var/log/app.log  # 谁正打开这个文件？
whyrun tree                   # 整棵进程树
whyrun tree 1234 --depth 3    # 只看 1234 的子进程，最多 3 层
whyrun port 8080 --json       # 结构化输出
```

---

## 📖 详细使用指南

<p align="center">
  <img src="./docs/terminal-demo.svg" alt="whyrun terminal demo" width="760">
</p>

### 1. 端口溯源 `port`

```bash
whyrun port <端口号> [--proto tcp|udp] [--json]
```

真实输出示例：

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

### 2. 进程画像 `pid`

```bash
whyrun pid 4469
whyrun pid 4469 --json | jq '.matches[0].ancestry[].name'
```

字段含义：`exe` 实际可执行文件、`cmdline` 完整启动参数、`cwd` 当前工作目录、`state` 内核状态、`started` 启动时间与已运行时长、`container` 容器短 ID（若在容器中）。

### 3. 名称正则检索 `name`

```bash
whyrun name 'chrome|firefox'       # 正则或
whyrun name 'java.*jar'            # 匹配完整命令行
```

### 4. 文件占用 `file`

```bash
whyrun file /data/locked.db
```

Linux 下会同时检查 `/proc/PID/fd`、`exe`、`cwd`、`root`，因此二进制本身、工作目录占用也能识别。

### 5. 进程树 `tree`

```bash
whyrun tree                 # 从所有根进程（含孤儿进程）开始
whyrun tree 1 --depth 2     # 从 PID 1 展开两层
whyrun tree --json          # 输出嵌套 JSON
```

### 6. 脚本化：JSON 契约与退出码

```bash
# 找到 nginx 监听的所有端口
whyrun name '^nginx' --json | jq -r '.matches[].process.ports[].local_port'

# 在 CI 中断言某端口必须空闲（被占用则 whyrun 返回 0，空闲返回 1）
whyrun port 8080 --json >/dev/null && echo "8080 BUSY" || echo "8080 FREE"
```

| 退出码 | 含义 |
| --- | --- |
| `0` | 找到匹配 |
| `1` | 未找到匹配 |
| `2` | 命令行参数用法错误 |
| `3` | 内部错误（如无法枚举进程） |

### 7. 环境变量

- `NO_COLOR`：设置后强制关闭 ANSI 颜色（输出到管道/文件时也会自动关闭）。

### 平台能力对照

| 能力 | Linux | macOS / BSD | Windows |
| --- | --- | --- | --- |
| 进程枚举 / PPID 链 | ✅ procfs 直读 | ✅ `ps` | ✅ CIM（`tasklist` 兜底） |
| 端口 → 进程 | ✅ procfs 直读 | ✅ `lsof` | ✅ `netstat -ano` |
| 文件 → 进程 | ✅ fd 直读 | ✅ `lsof` | ⚠️ 需先启用 `openfiles /local on` 并重启 |
| 容器 ID 识别 | ✅ cgroup | — | — |
| 启动时间 | ✅ btime 精确换算 | ✅ etime 反推 | ✅ CIM CreationDate |

> 🔒 权限说明：普通用户只能完整读取**自己名下**进程的 `/proc` 细节；查看其他用户进程的完整信息请使用 `sudo`（Linux/macOS）或以管理员身份运行（Windows）。

---

## 💡 设计思路与迭代计划

### 架构设计 🏗️

```
┌──────────────────────────────────────────────┐
│                  CLI (main.go)               │  子命令分发 / 彩色渲染 / JSON 契约
├──────────────────────────────────────────────┤
│            Engine（跨平台引擎层）             │  快照缓存 · 父进程链 · 进程树 · 检索
├───────────────┬──────────────┬───────────────┤
│ linux/procfs  │ darwin/BSD   │ windows       │
│ 纯 /proc 直读  │ ps + lsof    │ CIM + netstat │
└───────────────┴──────────────┴───────────────┘
```

- **跨平台抽象**：各操作系统实现统一的 `Inspector` 接口（构建标签隔离），引擎层与渲染层完全不感知平台差异；
- **可测试性优先**：所有外部命令输出（`netstat`/`lsof`/`ps`/CIM CSV）与 `/proc` 文本都先收敛为**纯函数解析器**，用抓取的文本夹具做单元测试，保证无法在 CI 运行 Windows/macOS 时也能验证解析正确性；
- **零依赖纪律**：只用标准库，杜绝供应链风险，交叉编译一次成型、静态链接无 libc 依赖（`CGO_ENABLED=0`）。

### 为什么选 Go？🤔

单语言即可静态交叉编译全部六大目标、标准库覆盖 `/proc` 文本解析所需的一切、无运行时安装负担——与「下载即用的单文件诊断工具」目标完全契合。

### 迭代路线图 🗺️

- [ ] `whyrun top`：轻量 CPU/内存实时排行（只读采样 `/proc` 与平台 API）
- [ ] `--watch` 模式：端口/文件占用变化时持续输出事件流
- [ ] 网络连接方向扩展：远端地址、ESTABLISHED 连接归属与聚合
- [ ] Windows 文件占用改用 `Restart Manager` API 实现免开启 `openfiles`
- [ ] 容器增强：关联 `docker inspect` 元信息（可选、显式开启）
- [ ] Shell 自动补全脚本（bash/zsh/fish/PowerShell）

欢迎在 Issues 中提出你最想要的能力！

---

## 📦 打包与部署指南

### 本地一键全平台打包

```bash
make release VERSION=v1.0.0
# 等价于
bash build.sh v1.0.0
```

产物输出到 `dist/`：6 个平台压缩包 + `SHA256SUMS.txt`。脚本自动注入版本号、提交哈希与构建时间（`-X main.version=...`）。

### 单独交叉编译

```bash
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -o whyrun-linux-arm64 .
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o whyrun-darwin-arm64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o whyrun.exe .
```

### 部署到服务器

单文件拷贝到 `/usr/local/bin/` 并 `chmod +x` 即可；也可放进容器镜像用于无 `lsof` 的精简镜像（distroless 场景）排障：

```dockerfile
COPY --from=builder /src/whyrun /usr/local/bin/whyrun
```

### 质量门禁

```bash
make fmt && make vet && make test && make build
```

---

## 🤝 贡献指南

欢迎 Issue、PR 与文档翻译！提交前请阅读 [CONTRIBUTING.md](./CONTRIBUTING.md)：

- 提交信息遵循 Angular 规范：`feat:` / `fix:` / `docs:` / `refactor:` / `test:`；
- **不接受引入第三方 Go 依赖的 PR**（如确有必要请先开 Issue 讨论）；
- 平台相关代码必须配文本夹具单元测试；
- 一个 PR 只做一件事。

---

## 📄 开源协议

本项目基于 [**MIT License**](./LICENSE) 开源，可自由用于个人与商业用途，保留版权声明即可。

---

<p align="center">如果 whyrun 帮你少记了三条命令，欢迎点一个 ⭐ 支持！</p>
