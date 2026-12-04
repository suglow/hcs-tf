# HCS Terraform Skill

把华为云 Stack（HCS）的部署需求告诉 AI 助手（Agent），它会对照原需求检查每个资源的参数和连接。信息不齐时，它会列出哪些对象还缺什么、需要你补什么。全部齐备后，它才回显完整清单，请你单独回复 **确认开始生成**。工程和审核图一起交付。看图后若要改参数或需求，Agent 会从需求识别重新走一轮，沿用仍适用的已确认值。

**第一次用，先看 [从一句需求到交付一个 web 子网](skill/references/first-deployment.md)。** 案例给出了可以直接发给 Agent 的话、真实样例文件和审核用的架构图，也演示了在线执行报错后怎样反馈和收到修订版。准备动手时，先[安装 Skill](#安装-skill)，再[发出第一条需求](#第一次使用)。

## 用它能完成什么

| 你要做的事 | 你会看到的结果 |
| --- | --- |
| 用文字描述需求，或交给支持看图的 Agent 一张架构图 | 一份新建与复用清单。区域、连线、网关或镜像来源有歧义时，Agent 当轮询问。已有对象可以由你提供 ID，或在 Provider 支持时按你确认的条件查询。 |
| 不知道参数怎么填、ID 在哪里找 | Agent 会说明参数用途和应填的内容。可直接选“教我在 HCS 界面查”，按指引找镜像、ECS 规格或 VPC，再回传实际 ID。[参数说明和查找示例](skill/references/parameter-help.md) |
| 核对本版清单，单独回复 `确认开始生成` | 带注释的模块化 Terraform 工程和正式的 `terraform.tfvars`。Agent 对照独立的批准记录核对文件，再沿代码检查值实际传给哪个对象。修订工程时重新核对本版清单并授权。 |
| 判断输入是否合理 | 填完网段或网关就能发现是否填错 VPC、网关是否越界、同一 VPC 内规划的子网是否重叠。Agent 会指出有问题的对象，请你修正并复验。已有 VPC 只提供 ID 时会标出还需核对的网段。[参数合理性示例](skill/references/input-plausibility.md) |
| 查看离线验证结果 | 静态检查和模拟测试报告，说明哪些资源与连接通过了检查。部署目标为 Terraform **0.12.31**、HCS Provider **2.4.29**。包内 Terraform **1.17.1** 用于离线验证模型，模块化部署工程的检查结果单独列出。 |
| 审核初版或修改版 | 每版工程都直接交付可离线打开的 `ARCHITECTURE.svg` 和审核页 `ARCHITECTURE.md`。图按最终根模块、子模块和正式参数绘制，供你核对新建或复用的资源、连线和实际规划值。[打开子网示例图](skill/examples/confirmed-subnet/deployment/ARCHITECTURE.svg) |
| 交给同事部署，或带着错误回来 | 操作员按 `OPERATIONS.md` 人工审核计划和执行。出错时，把交付编号及脱敏日志发回对话，Agent 据此定位原因。涉及代码或参数修复时，会复验并给出新的交付编号。[人工反馈说明](skill/references/online-feedback.md) |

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

准备本仓库的 `main` 分支副本，可以用 Git 检出，也可以由同事把完整副本带入离线环境。在能看到 `skill/` 的仓库根目录运行下面对应平台的命令，将整个目录安装为 `hcs-terraform`。目录里已带两端预编译的 `hcs-tf`、验证用的 Terraform 1.17.1、HCS Provider 2.4.29 和示例。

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

安装并通过自检后，在一个可写的工作目录启动 Agent，按上表加载 `hcs-terraform`，把下面这句话发给它。

> 使用 hcs-terraform。我要在已有的 VPC 中给 web 新建一个子网。请先问我缺少的信息，再把完整参数表发给我核对。

接下来，按你的真实环境回答区域、VPC 来源、网段和网关。刚接触 Terraform 可以跟着[完整对话案例](skill/references/first-deployment.md)做一遍。安装后断网也可以打开 Skill 目录下的 `references/first-deployment.md`。想在终端自己复现生成、验证和修复，再看[命令行练习](docs/tutorial.md)。

## 开发与维护

仓库的 `skill/` 是完整的安装目录。维护者运行发布构建时会更新这里的版本化二进制和离线资产，同时生成单平台归档供离线传递。[开发与发布](docs/development.md) · [技术文档](docs/README.md) · [项目许可证](LICENSE) · [第三方许可](THIRD_PARTY.md)
