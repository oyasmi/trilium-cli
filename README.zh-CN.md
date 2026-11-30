<div align="center">

# trilium

**[Trilium Notes](https://github.com/TriliumNext/Trilium) 命令行工具 —— 为 AI Agent 而生，人用起来同样顺手。**

[![Release](https://img.shields.io/github/v/release/oyasmi/trilium-cli?style=flat-square)](https://github.com/oyasmi/trilium-cli/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/oyasmi/trilium-cli/ci.yml?branch=master&label=CI&style=flat-square)](https://github.com/oyasmi/trilium-cli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/oyasmi/trilium-cli?style=flat-square)](go.mod)
[![License](https://img.shields.io/github/license/oyasmi/trilium-cli?style=flat-square)](LICENSE)

[English](README.md) | **简体中文**

[核心特性](#核心特性) · [安装](#安装) · [配置](#配置) · [快速上手](#快速上手) · [常用场景](#常用场景) · [AI Agent](#ai-agent-与自动化) · [命令参考](#命令与快捷方式参考) · [常见问题](#常见问题)

</div>

---

`trilium` 通过 Trilium 官方接口（[ETAPI](https://docs.triliumnotes.org/user-guide/advanced-usage/etapi)）连接你的笔记服务器，让你可以在终端、Shell 脚本或 AI 编程 Agent 中高效地搜索、阅读、编辑和整理知识库。

```console
$ trilium search '#status=todo' --in N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review
OaVTKVwlYbCb	text	Launch checklist

$ trilium edit 2CgAMHEAjVXT --old "<p>Q3 budget approved.</p>" --new "<p>Q3 budget approved (final).</p>"
edited 2CgAMHEAjVXT 1 replacement: 26 → 34 bytes

$ trilium attr 2CgAMHEAjVXT '#status=done'
set #status=done on 2CgAMHEAjVXT

$ trilium append @today "<p>Finalized Q3 budget review.</p>"
appended HN04PrpcQg3H (@today) +34 bytes: 58 → 92 bytes
```

## 核心特性

- **为 AI Agent 深度优化，极省 Token** —— 输出简短、稳定、面向行：每条笔记一行（ID 在最前，制表符分隔），每次写入只输出一行结果。典型 `get -m` 输出比原始 ETAPI JSON 缩减约 76%，`ls -d 2` 缩减约 93%。仓库自带开箱即用的 [Agent Skill](skills/trilium/)，并支持 `--json`（JSON Lines）输出方便脚本集成。
- **按字节精确读写，绝不暗改内容** —— HTML、代码和二进制附件全部原样传输与存储，工具绝不会在背后改写或破坏你的笔记格式。
- **完整覆盖 ETAPI 能力** —— 支持笔记读写、树结构移动与克隆、标签与关系、附件、修订版本、日记快捷方式、历史记录、恢复删除、Markdown/ZIP 导入导出以及服务端备份。
- **默认安全，保护知识库数据** —— 拒绝将笔记移动或克隆到自身子树、拒绝误删笔记的最后一个位置、拒绝 `create --id` 覆盖已有笔记、修改系统笔记（`root` / `_…`）需显式加 `--force`、`edit` 替换全有或全无、部分失败时明确提示现状，且支持通过 `undelete` 恢复误删笔记。
- **零依赖单文件二进制** —— 提供 macOS、Linux、Windows（`amd64` 与 `arm64`）预编译版本，无需运行环境，无需配置文件，设置两个环境变量即可上手。

## 安装

### 方式一：交给你的 AI Agent 安装或更新（推荐）

把下面这段提示词直接发送给 **Claude Code**、**Codex** 或其他编程 Agent。它会自动下载最新版本、校验 SHA-256 哈希，并一步到位安装（或更新）`trilium` 可执行文件和配套的 [Agent Skill](skills/trilium/)。以后想升级时再发送一次即可。

<details>
<summary><strong>点击展开并复制 AI Agent 安装 / 更新提示词</strong></summary>

```text
在这台电脑上安装或更新 `trilium` 命令行工具（https://github.com/oyasmi/trilium-cli）及其 agent skill。请逐步执行，最后告诉我你做了什么。

1. 检查现状：运行 `trilium --version`（记下版本；如果已安装，用 `command -v trilium`，Windows 上用 `where trilium` 查出可执行文件的位置）。再看看你自己的 skills 目录里是否已有名为 `trilium` 的 skill 目录。
2. 查最新版本：请求 https://api.github.com/repos/oyasmi/trilium-cli/releases/latest ，读取 `tag_name`（例如 v0.1.2；可执行文件显示的版本不带 "v"：`trilium 0.1.2 (commit …)`）。如果已安装的可执行文件已经是这个版本，就跳过第 5 步，但其余步骤照做：skill 可能过时或缺失。
3. 选择适合本机系统和 CPU 的文件：`trilium_<不带 v 的版本号>_<os>_<arch>.tar.gz`，os 为 darwin 或 linux，arch 为 amd64 或 arm64；Windows 上是 `…_windows_<arch>.zip`。把它和同一个 release 里的 `checksums.txt` 下载到一个新建的临时目录，用 checksums.txt 校验压缩包的 SHA-256，不一致就停止。
4. 解压。压缩包里有可执行文件 `trilium`（Windows 上是 `trilium.exe`），skill 在 `skills/trilium/` 目录。
5. 安装可执行文件：
   - 更新：直接替换原位置的旧文件。
   - 新装：放到 `~/.local/bin`（不存在就创建），Windows 上放到 `%LOCALAPPDATA%\Programs\trilium`。如果该目录不在 PATH 中，告诉我应该往 shell 配置文件里加哪一行，不要自己改配置文件。
   - macOS 上如果系统因为"来自互联网"而阻止运行，执行 `xattr -d com.apple.quarantine <路径>`。
   - 需要 sudo 或要写入我的主目录以外的位置时，先问我。
6. 安装 skill：把整个 `skills/trilium` 目录复制到你所属 agent 的 skills 目录（Claude Code：`~/.claude/skills/trilium`；Codex：`~/.codex/skills/trilium`；其他 agent：对应的目录，不确定就问我）。如果已有 `trilium` skill 目录，先和新的比较：有差异就整个替换旧目录（不要留下过时的参考文件），完全相同就保持不动。
7. 验证：`trilium --version` 必须显示新版本。如果已设置 TRILIUM_URL 和 TRILIUM_ETAPI_TOKEN，再运行 `trilium info`，确认显示 `auth:    ok`。如果没有设置，告诉我设置方法：在 Trilium 中打开 选项 → ETAPI 创建 token，然后 `export TRILIUM_URL=<我的 Trilium 地址>`、`export TRILIUM_ETAPI_TOKEN=<token>`。不要显示 token，除非我要求，否则不要把它写进任何文件。
8. 删除临时目录，然后汇报：可执行文件的旧版本 → 新版本（或"已是最新"）、skill 是新装 / 已更新 / 无变化、两者的路径，以及我还需要做的事。
```

</details>

### 方式二：下载预编译二进制

前往 [Releases 页面](https://github.com/oyasmi/trilium-cli/releases) 下载对应系统的压缩包，解压后将 `trilium`（Windows 下为 `trilium.exe`）放入 `PATH` 目录中（例如 `~/.local/bin` 或 `/usr/local/bin`）。

| 平台 | 架构 | 压缩包文件名 |
| --- | --- | --- |
| **macOS** | Apple Silicon (`arm64`) / Intel (`amd64`) | `trilium_<version>_darwin_<arch>.tar.gz` |
| **Linux** | x86_64 (`amd64`) / ARM64 (`arm64`) | `trilium_<version>_linux_<arch>.tar.gz` |
| **Windows** | x86_64 (`amd64`) / ARM64 (`arm64`) | `trilium_<version>_windows_<arch>.zip` |

每个发布包内均包含可执行文件、说明文档以及位于 `skills/trilium/` 的 AI Agent Skill，并附带 `checksums.txt` 可供 SHA-256 校验。

> [!NOTE]
> 在 macOS 上，如果下载后的二进制文件被系统安全策略拦截，可执行以下命令解除隔离属性：
> `xattr -d com.apple.quarantine "$(command -v trilium)"`

### 方式三：使用 Go 安装

需要 **Go 1.27** 或更高版本：

```bash
go install github.com/oyasmi/trilium-cli/cmd/trilium@latest
```

*（如需同时安装 AI Agent Skill，请从本仓库复制 [`skills/trilium/`](skills/trilium/) 目录。）*

## 配置

只需 3 步即可连接你的 Trilium 服务器：

1. **创建 ETAPI 令牌** —— 在 Trilium 中打开 **选项 → ETAPI**，点击 **创建新的 ETAPI 令牌** 并复制生成的 Token。
2. **设置环境变量** —— 将以下内容加入你的 Shell 配置文件（如 `~/.bashrc`、`~/.zshrc` 或 PowerShell Profile）以便长期生效：

   **macOS / Linux（Bash、Zsh）**
   ```bash
   export TRILIUM_URL="https://notes.example.com"   # 你在浏览器中打开 Trilium 的地址
   export TRILIUM_ETAPI_TOKEN="<你的 token>"
   ```

   **Windows（PowerShell）**
   ```powershell
   $env:TRILIUM_URL = "https://notes.example.com"
   $env:TRILIUM_ETAPI_TOKEN = "<你的 token>"
   ```

3. **验证连接是否正常**：

   ```console
   $ trilium info
   server:  https://notes.example.com (Trilium 0.106.1)
   auth:    ok
   notes:   424 active, 160 deleted
   inbox:   tA1b2C3d "Inbox"
   agent:   (not set)
   ```

### 环境变量一览

| 变量名 | 是否必填 | 说明 |
| --- | --- | --- |
| `TRILIUM_URL` | 是 | Trilium 服务器地址（末尾带不带 `/` 或 `/etapi` 均可自动处理）。 |
| `TRILIUM_ETAPI_TOKEN` | 是 | 在 Trilium **选项 → ETAPI** 中生成的访问令牌。 |
| `TRILIUM_AGENT` | 否 | 可选的 Agent 名称；设置后，通过本工具新建的笔记会自动带上 `#agent=<名称>` 标签。 |

> [!TIP]
> 执行 `trilium create` 时如果不指定 `-p <父笔记>`，新笔记会默认放入收件箱（`@inbox`，即带有 `#inbox` 标签的笔记）。若知识库中尚无 `#inbox` 笔记，会自动回退到今天的日记并给出提醒。可运行 `trilium info` 查看当前收件箱，或用 `trilium create Inbox -p root -a '#inbox'` 快速创建一个。

## 快速上手

30 秒体验最常用的核心流程 —— 搜索、阅读、新建、记日记与浏览目录：

```console
# 1. 在指定项目下搜索笔记
$ trilium search budget --in N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review

# 2. 查看笔记详情与原始内容
$ trilium get 2CgAMHEAjVXT
---
id: 2CgAMHEAjVXT
title: Budget review
type: text (text/html)
parents: N2lwDR1ByORY
attrs: #status=todo
children: 0
attachments: 0
created: 2026-10-25 18:42
modified: 2026-10-25 18:42
---
<p>Q3 budget approved.</p>

# 3. 在指定父笔记下新建一条笔记
$ trilium create "Supplier call" "<p>Delivery moved to Friday.</p>" -p N2lwDR1ByORY
created J7UZ1SubYZw6 text "Supplier call" in N2lwDR1ByORY

# 4. 往今天的日记里追加一条记录
$ trilium append @today "<p>Called the supplier.</p>"
appended HN04PrpcQg3H (@today) +27 bytes: 58 → 85 bytes

# 5. 列出子笔记
$ trilium ls N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review
OaVTKVwlYbCb	text	Launch checklist
J7UZ1SubYZw6	text	Supplier call
```

运行 `trilium help` 查看完整命令列表，`trilium help <命令>` 查看具体参数与示例，`trilium help search` 查看内置搜索语法速查表。

## 常用场景

### 搜索与浏览

直接使用 Trilium 原生搜索语法（`trilium help search` 内置速查表）：

```bash
trilium search meeting notes
trilium search '#status=todo' --in <项目> --sort dateModified --desc
trilium search 'note.title="report.pdf"'       # 值包含 "." 或 "-" 时需要加引号
trilium ls <项目> -d 2                         # 树形查看 2 层子笔记
```

### 阅读笔记

支持单次读取多条笔记、快速纯文本预览，或导出原始字节内容：

```bash
trilium get <id1> <id2>                        # 一次读取多条笔记
trilium get <id> --text                        # 易读的纯文本视图
trilium get <id> -m                            # 仅查看元数据头部
trilium get <id> -c > page.html                # 仅输出原始存储内容
trilium get <image-id> -o photo.png            # 保存图片或二进制笔记到本地文件
```

### 新建与写入

文本笔记（`text`）底层存储 HTML。内容较长或包含特殊 Shell 字符时，建议通过 `-f` 从文件读取（或 `-f -` 从标准输入读取）：

```bash
trilium create "Release plan" -f plan.html -p <父笔记>
trilium create -f script.py -p <父笔记>        # 自动根据扩展名识别为代码笔记与 MIME 类型
trilium append <id> "<p>One more thing.</p>"   # 追加到末尾（--top 可插入开头）
trilium put <id> -f page.html                  # 整体替换内容
```

### 精确局部修改

`edit` 对存储内容执行按字节的精确查找替换。所有 `--old`/`--new` 替换对原子生效——只要有一处找不到或匹配不唯一，整个笔记都不会被改动：

```console
$ trilium edit 2CgAMHEAjVXT \
    --old "<p>Q3 budget approved.</p>" \
    --new "<p>Q3 budget approved (final).</p>"
edited 2CgAMHEAjVXT 1 replacement: 26 → 34 bytes
```

### 用标签、关系、移动与克隆整理笔记

```console
$ trilium attr 2CgAMHEAjVXT '#status=done' '~seeAlso=J7UZ1SubYZw6'
set #status=done on 2CgAMHEAjVXT
set ~seeAlso=J7UZ1SubYZw6 on 2CgAMHEAjVXT

$ trilium mv OaVTKVwlYbCb 1DKciU1K11Yy
moved OaVTKVwlYbCb "Launch checklist": N2lwDR1ByORY → 1DKciU1K11Yy

$ trilium branch add OaVTKVwlYbCb N2lwDR1ByORY
cloned OaVTKVwlYbCb into N2lwDR1ByORY (branch N2lwDR1ByORY_OaVTKVwlYbCb)
```

### 上传附件与嵌入图片

上传图片附件后，直接把输出的 `embed:` HTML 片段放进文本笔记即可显示：

```console
$ trilium att add 2CgAMHEAjVXT -f chart.png
added attachment ldExtmPZnwBR to 2CgAMHEAjVXT: "chart.png" image/png 69 bytes
embed: <img src="api/attachments/ldExtmPZnwBR/image/chart.png">
```

### 日记与时间笔记

所有接受笔记 ID 的地方都可以直接使用 `@` 日期快捷方式：

```bash
trilium append @today -f entry.html
trilium get @yesterday --text
trilium ls @2026-10                            # 查看某个月的全部每日笔记
```

### 导入 Markdown 与导出子树

让 Trilium 自动将 Markdown 转为富文本笔记，或将任意子树导出为 ZIP 压缩包：

```console
$ trilium import N2lwDR1ByORY plan.md
imported 2EfMSwP15Bnb "plan" into N2lwDR1ByORY

$ trilium export N2lwDR1ByORY -o project-backup.zip --format markdown
```

### 历史记录、修订版本与恢复误删

删除的笔记不会立刻彻底消失，可以通过 `history` 查找并用 `undelete` 一键恢复：

```bash
trilium history -n 20
trilium undelete <id>
trilium rev ls <id>                            # 查看历史修订版本
trilium rev add <id>                           # 大改前手动保存一个修订快照
```

## AI Agent 与自动化

### 内置 Agent Skill

仓库自带专门编写的 [`skills/trilium/`](skills/trilium/) Skill，系统教会 AI Agent 掌握 Trilium 的核心数据模型、HTML 编写规范、搜索语法、Boxicons 图标规范、安全编辑模式与常见避坑指南（包含 `SKILL.md` 与 `references/`）。

- **Claude Code** —— 复制到 `~/.claude/skills/trilium`（全局可用）或项目内的 `.claude/skills/trilium`：
  ```bash
  cp -r skills/trilium ~/.claude/skills/
  ```
- **Codex** —— 复制到 `~/.codex/skills/trilium`：
  ```bash
  cp -r skills/trilium ~/.codex/skills/
  ```
- **其他 Agent** —— 将 [`skills/trilium/SKILL.md`](skills/trilium/SKILL.md) 加入系统提示词，并允许 Agent 按需读取 [`skills/trilium/references/`](skills/trilium/references/) 中的参考文档。

### 显著节省上下文 Token

相比直接调用原始 ETAPI，本工具能大幅减少返回体积（基于 Trilium 0.106.1 实测，详见 [docs/token-audit.md](docs/token-audit.md)）：

| 常见场景 | `trilium` 输出 | 原始 ETAPI 响应 | 体积缩减 |
| --- | ---: | ---: | ---: |
| `get -m`（含 3 个属性的笔记） | 242 B | 1,022 B | **减少 76%** |
| `search`（单行结果，不含标题） | 19 B | 640 B | **减少 97%** |
| `ls -d 2`（52 个节点） | 2,386 B | 35,857 B | **减少 93%** |

### 多 Agent 协作与脚本集成

- **区分不同 Agent 的写入来源** —— 为每个 Agent 设置 `TRILIUM_AGENT=<名称>`，它创建的每条笔记都会自动带上 `#agent=<名称>` 标签，随时可查：
  ```bash
  trilium search '#agent="claude-1"'
  ```
- **结构化 JSON 输出** —— 任何命令加上 `--json` 都会输出 JSON Lines（字段名与 ETAPI 一致），方便与 `jq` 及自动化脚本配合。

> [!IMPORTANT]
> **每条笔记请保持单一写入者。** Trilium 的 ETAPI 不提供条件写入 / ETag 校验，如果两个 Agent 同时修改同一条笔记，后写入者可能覆盖前者的更改。请为不同 Agent 分配各自负责的笔记（共享日志建议每条记录独立一条笔记）。

## 命令与快捷方式参考

### 笔记快捷方式

凡是需要传入 `<note>` 的位置，都可以直接写笔记 ID、`root`，或以下快捷方式：

| 快捷方式 | 含义 |
| --- | --- |
| `@inbox` | 收件箱（带 `#inbox` 标签的笔记；若无则回退至今日日记，再无则回退至 `root`） |
| `@today` `@yesterday` `@tomorrow` | 今天 / 昨天 / 明天的日记 |
| `@2026-10-25` | 指定日期的日记（`YYYY-MM-DD`） |
| `@2026-W43` | 周笔记（需在日历根笔记上启用 `#enableWeekNote`） |
| `@2026-10` / `@2026` | 月笔记 / 年笔记 |

与 Trilium 本身行为一致，日记类快捷方式在目标笔记不存在时会自动创建，日期按本机时区计算。

### 命令一览

| 分类 | 命令 | 说明 |
| --- | --- | --- |
| **日常** | `search <query...>` | 使用 Trilium 搜索语法查找笔记 |
| | `ls [note]` | 列出子笔记（`-d` 指定层级深度，`-l` 显示详情） |
| | `get <note>...` | 查看笔记元数据与内容（支持 `--text`、`-c`、`-m`、`-o`） |
| | `create <title> [content]` | 新建笔记（默认父笔记为 `@inbox`） |
| | `append <note> [content]` | 追加内容到末尾（`--top` 可插入到开头） |
| | `edit <note>` | 对存储内容执行精确查找替换（全有或全无） |
| | `put <note> [content]` | 整体替换笔记内容 |
| | `rm <note>...` | 删除笔记（含子笔记时需加 `-r`） |
| **整理** | `update <note>` | 修改笔记标题、类型或 MIME 类型 |
| | `attr <note> [ops...]` | 查看或增删改 `#标签` 与 `~关系` |
| | `mv <note> <new-parent>` | 移动笔记到新父节点（克隆笔记需配合 `--from`） |
| | `branch <ls\|add\|set\|rm>` | 管理笔记在树中的挂载位置与克隆 |
| | `att <ls\|get\|add\|put\|update\|rm>` | 管理笔记附件 |
| | `rev <ls\|get\|add>` | 查看、读取并手动保存修订版本 |
| **更多** | `history` | 查看最近创建、修改与删除的笔记 |
| | `undelete <noteId>` | 恢复已删除的笔记及其子树 |
| | `import <parent> <file>` | 导入 `.md` 文件或 `.zip` 导出包 |
| | `export <note>` | 将笔记及其子树导出为 `.zip` 压缩包 |
| | `backup [name]` | 触发 Trilium 服务端数据库备份 |
| | `info` | 检查连通性、认证状态、笔记统计与收件箱 |
| | `version` / `help` | 查看版本号或命令 / 搜索语法详细帮助 |

### 退出码

| 退出码 | 含义 |
| :---: | --- |
| `0` | 成功（包括搜索或列表无匹配结果） |
| `1` | 操作失败、API 报错或网络错误（例如 `edit` 未匹配到目标文本） |
| `2` | 命令用法错误、参数非法或缺少环境变量配置 |
| `3` | 目标资源不存在（`*_NOT_FOUND`） |

## 常见问题

| 现象 | 原因与解决方法 |
| --- | --- |
| `TRILIUM_URL is not set` / `TRILIUM_ETAPI_TOKEN is not set` | 请按[配置](#配置)一节导出这两个环境变量。地址末尾带不带 `/` 或 `/etapi` 均可。 |
| `could not reach TRILIUM_URL` | 检查服务器地址拼写、网络/代理连通性，以及 Trilium 服务是否正在运行。 |
| `Not authenticated [NOT_AUTHENTICATED]` | Token 无效或已被撤销。请在 Trilium **选项 → ETAPI** 中重新创建一个。 |
| `search` 搜不到结果 | 包含 `.` 或 `-` 的值必须加引号（如 `note.title="hello.py"`、`#date="2026-10-25"`），同时用单引号包住整个查询以防 Shell 转义：`trilium search '#status=todo'`。 |
| 写入的文字全挤成了一行 | `text` 笔记存储的是 HTML。请用 `<p>…</p>` 包裹段落；纯文本请使用代码笔记；Markdown 可用 `trilium import <父笔记> file.md` 自动转换。 |
| 以 `-` 开头的文本被当成了参数报错 | 在参数前加上 `--`（如 `trilium append <id> -- "- item"`），或通过 `-f FILE` 从文件传入。 |
| 无法读取或修改加密笔记 | 受保护（加密）笔记按 Trilium 设计无法通过 ETAPI 访问或修改。 |

## 兼容性

已在 **Trilium（TriliumNext）0.106.1** 上完整测试。较老版本的 Trilium 服务器可能缺少部分新接口（如 `undelete`、`history`、修订版本列表、周笔记或笔记计数统计），其余命令仍可正常使用。

## 参与贡献

欢迎提交 Issue 和 Pull Request！项目的架构与设计说明见 [docs/design.md](docs/design.md)。

```bash
make build      # 编译生成 ./trilium
make test       # 运行 go vet、单元测试与命令测试
make lint       # 运行 golangci-lint
make e2e        # 针对真实服务器运行端到端测试（仅在临时创建的沙盒笔记内写入）
make tokens     # 运行 Token 体积审计（docs/token-audit.md）
```

## 许可证

基于 [Apache License 2.0](LICENSE) 开源。
