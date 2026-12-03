# HCS Terraform Skill

把华为云 Stack（HCS）的文字需求或架构图交给 AI，生成可复核的 Terraform 工程。支持 Windows AMD64 和 Linux AMD64。架构图片由支持看图的 AI 助手读取。

- **整理需求**　读取架构图或文字时，当轮追问缺失参数和冲突连线。客户明确选择提供现有 ID、在线查询或引用本工程资源，并确认实际值与查询条件。
- **交付部署参数**　将客户批准的输入写入部署根目录的 `terraform.tfvars`，用独立确认记录核对文件，并检查参数最终连接到哪个资源。[部署参数教程](docs/tutorial.md#正式交付一份确认过的参数文件)
- **生成脚本**　根据内置 HCS Provider 2.4.29 的字段目录生成 `main.tf`。部署脚本面向 Terraform 0.12.31。
- **看图审核**　每次生成或修改部署脚本后，Agent 都会询问是否绘图。可以用离线 SVG 或 Mermaid 查看完整拓扑，并按资源实例核对参数值。 [SVG 示例](skill/references/confirmed-subnet.svg) · [Mermaid 示例与参数说明](skill/references/deployment-diagram.md#随包子网案例)
- **离线验证与修复**　用包内工具模拟检查资源配置和连线。按客户已确认的要求修正错连或多出的资源，并保留验证报告。
- **人工反馈后的离线诊断**　交付资源定位表与人工运行说明。操作员通过 Chat 返回审阅后的 Terraform 日志，Agent 在离线环境定位问题、修复并回归。[执行反馈与诊断](skill/references/online-feedback.md)

## 选择 Agent

这套 Skill 使用通用的 `SKILL.md` 格式。Agent 需要能读取整个 Skill 目录、在 Windows 或 Linux AMD64 上执行本地命令，并能在项目中写入生成文件。离线验证还需要允许本机回环通信。[Agent Skills 规范](https://agentskills.io/specification)

| Agent | 安装目录 | 在会话中调用 |
| --- | --- | --- |
| Codex | 共享目录 `~/.agents/skills` | `$hcs-terraform` 或从 Skill 列表选用。[Codex 文档](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills) |
| Pi | 同一共享目录 | `/skill:hcs-terraform`。[Pi 文档](https://docs.pi.dev/latest/skills) |
| OpenCode | 同一共享目录 | `@hcs-terraform`，或请 Agent 加载 Skill ID `hcs-terraform`。[OpenCode 文档](https://opencode.ai/docs/skills/) |
| DeepSeek Harness（`dsh`） | 同一共享目录。自定义 `DSH_AGENTS_HOME` 时用其下的 `skills/` | 在 `/` 菜单选择 `hcs-terraform`，或输入 `/hcs-terraform`。自定义配置需启用本地 Skill 加载和命令执行。[发现目录](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/subsystems/skills.md) · [调用方式](https://github.com/deepseek-ai/deepseek-harness/blob/master/packages/client/ui-skill/README.md) |
| Hermes Agent | Hermes 的用户或 profile 下的 `skills/`，也可配置读取共享目录 | `/hcs-terraform`。[Hermes 文档](https://hermes-agent.nousresearch.com/docs/user-guide/features/skills) |

## 安装 Skill

用 Git 检出本仓库的 `main` 分支，在仓库根目录运行对应平台的命令。复制整个 `skill/`，并保留安装目录名 `hcs-terraform`。目录里已带两端预编译的 `hcs-tf`、验证用的 Terraform 1.17.1、HCS Provider 2.4.29 和示例。

以下命令默认安装到共享目录。首次安装时直接运行。更新时先把旧的 `hcs-terraform` 目录移到 Agent 不扫描的位置，再运行安装命令。

### Windows AMD64 · PowerShell

```powershell
$skillsRoot = if ($env:HCS_SKILLS_DIR) { $env:HCS_SKILLS_DIR } else { Join-Path $HOME '.agents/skills' }
$skillDir = Join-Path $skillsRoot 'hcs-terraform'
if (Test-Path -LiteralPath $skillDir) { throw "Skill directory already exists: $skillDir" }
New-Item -ItemType Directory -Force -Path $skillsRoot -ErrorAction Stop | Out-Null
Copy-Item -LiteralPath './skill' -Destination $skillDir -Recurse -ErrorAction Stop
& (Join-Path $skillDir 'bin/windows_amd64/hcs-tf.exe') doctor --json
```

### Linux AMD64 · Shell

```sh
skills_root="${HCS_SKILLS_DIR:-$HOME/.agents/skills}"
skill_dir="$skills_root/hcs-terraform"
mkdir -p "$skills_root" &&
  test ! -e "$skill_dir" &&
  test ! -L "$skill_dir" &&
  cp -R ./skill "$skill_dir" &&
  "$skill_dir/bin/linux_amd64/hcs-tf" doctor --json
```

自检输出 `"status":"passed"` 后，在对应 Agent 中开一个新会话使用。安装和离线验证无需另外安装 Terraform、Provider、Go、Python 或 Docker，也无需 HCS 凭证。如果 Agent 跑在 WSL 或远程工作区，请在实际执行命令的环境安装，并选择该环境的系统版本。

### Hermes 或自定义目录

只为 Hermes 安装时，在运行上面的安装命令前先指定目标。在默认 Windows 或 Linux 环境中对应如下。

```powershell
$hermesRoot = if ($env:HERMES_HOME) { $env:HERMES_HOME } else { Join-Path $env:LOCALAPPDATA 'hermes' }
$env:HCS_SKILLS_DIR = Join-Path $hermesRoot 'skills'
```

```sh
export HCS_SKILLS_DIR="${HERMES_HOME:-$HOME/.hermes}/skills"
```

使用 Hermes 命名 profile 时，将 `HCS_SKILLS_DIR` 指向该 profile 实际的 `skills/` 目录。已经安装到共享目录的用户，也可在对应 Hermes 配置的 `skills.external_dirs` 列表加入 `~/.agents/skills`，共用同一副本。[Hermes 默认数据目录](https://hermes-agent.nousresearch.com/docs/reference/package-management) · [外部 Skill 目录](https://hermes-agent.nousresearch.com/docs/user-guide/features/skills#external-skill-directories)

只为某个项目安装时，也可将 `HCS_SKILLS_DIR` 设为该项目的 `.agents/skills` 绝对路径，然后从该项目启动 Agent。其他支持 Agent Skills 的工具，可将同一个目录复制到它自己的 Skill 搜索路径。支持文件读取和终端执行、但没有自动发现功能的工具，可以在会话中指定已安装 `SKILL.md` 的绝对路径。

## 第一次使用

按上表加载 `hcs-terraform`，然后输入下面的示例。

> 使用 HCS Terraform Skill。只在已经存在的生产 VPC 中新建一个应用子网，VPC ID 由我提供。先列出要创建和复用的资源，以及待确认的参数。确认后生成 `main.tf`、执行离线验证，并给我脚本和报告的路径。

Skill 交付脚本、测试和报告，实际部署由部署人员在目标 HCS 环境中复核。[三分钟了解方案](docs/overview.md) · [案例教程](docs/tutorial.md)

## 开发与维护

仓库的 `skill/` 是完整的安装目录。维护者运行发布构建时会更新这里的版本化二进制和离线资产，同时生成单平台归档供离线传递。[开发与发布](docs/development.md) · [技术文档](docs/README.md) · [项目许可证](LICENSE) · [第三方许可](THIRD_PARTY.md)
