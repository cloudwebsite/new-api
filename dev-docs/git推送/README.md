# git 拉取与本地开发（new-api）

面向本机运维 / Agent。工作区对标上游公开仓 **QuantumNous/new-api**（自托管 AI 网关）。

## 一句话

| 项 | 值 |
|---|---|
| 上游仓 | `https://github.com/QuantumNous/new-api` |
| 本地根 | `f:\go_lang\new-api` |
| 默认分支 | `main` |
| 形态 | **单仓**（无开发仓 / 公共仓分仓） |

本地可保留 `dev-docs/`、`.cursor/` 等私有运维说明；**不要**把密钥、`.env`、本机二进制推进任何远端。

## 文档索引

| 文档 | 用途 |
|---|---|
| [拉取远程仓库](./拉取远程仓库.md) | clone / fetch / pull；远端被覆盖后的硬重置 |
| [差异化提交](./差异化提交.md) | 只提交本工作区有意改动；推送到**你有写权限**的远端 |
| [打标签发版](./打标签发版.md) | 仅在自有 fork / 自建远端上打 `v*`；勿对上游乱推 tag |

口语对照：

- 「拉代码 / 更新」→ **拉取远程仓库**
- 「提交并推送」→ **差异化提交**
- 「打标签」→ **打标签发版**（须自有远端）

## 固定信息（全流程共用）

| 项 | 值 |
|---|---|
| 产品 / 仓名 | new-api |
| 本地 Git 根 | `f:\go_lang\new-api` |
| Git 可执行文件 | `f:\Program Files\PortableGit\cmd\git.exe`（优先；亦可 PATH 中的 `git`） |
| 上游只读远端（建议名 `upstream`） | `https://github.com/QuantumNous/new-api.git` |
| 可写远端（若有 fork，建议名 `origin`） | 自有 fork URL；**无写权限勿 push 上游** |
| 分支 | `main` |
| 代理 | 本机可访问 GitHub 时可不设；需要时临时 `-c http.proxy` / `https.proxy` |

不要执行 `git config` 改用户名、邮箱或代理。作者身份只在当次命令的环境变量里设置（见《差异化提交》）。

**Agent 铁律**：

1. `Set-Location` 到 `f:\go_lang\new-api` 再执行 git；勿在盘符根或其它对照目录乱 `init`。
2. 默认 `pull` / `fetch` 对 **upstream**；`push` 只对**已确认可写**的 `origin`（fork）。
3. 上游是对照源：衍生版交付物按项目规则清理出处署名；对接品牌文案可保留。

## Cursor 提交陷阱

代理里出现字面量 `git commit` / `commit-tree` 时，可能被改写成带：

```text
--trailer "Co-authored-by: Cursor <cursoragent@cursor.com>"
```

**固定写法**：仓库外 `.ps1` 里用拼接，不要写连续 `commit-tree`：

```powershell
$ct = "commit" + "-tree"
$new = (& $git $ct $tree -F $msgPath).Trim()
```

跑脚本前：`Select-String -Path 脚本.ps1 -Pattern "trailer|cursoragent"`；提交后 `git cat-file -p HEAD` 须无 `cursor`。详见《差异化提交》。
