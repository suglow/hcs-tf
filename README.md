# HCS Terraform Skill

把华为云 Stack（HCS）的文字需求或架构图交给 AI，生成可复核的 Terraform 工程。支持 Windows AMD64 和 Linux AMD64。架构图片由支持看图的 AI 助手读取。

- **整理需求**　列出要新建、复用和待确认的资源，核对网段、端口和资源连线。
- **生成脚本**　根据内置 HCS Provider 2.4.29 的字段目录生成 `main.tf`。部署脚本面向 Terraform 0.12.31。
- **离线验证与修复**　用包内工具模拟检查资源配置和连线。按客户已确认的要求修正错连或多出的资源，并保留验证报告。

## 安装到 Codex

获取本仓库的 `main` 分支后，在仓库根目录运行对应平台的命令。Git 中的 `skill/` 已包含 Windows 和 Linux 的预编译 `hcs-tf`、验证用的 Terraform 1.17.1、HCS Provider 2.4.29 和示例。复制整个目录即可安装，离线验证无需另外安装 Terraform、Provider、Go、Python 或 Docker。

首次安装使用以下命令。若已经安装同名 Skill，先把旧目录移到 `.agents/skills` 之外留存，再安装新版本。[Codex 本地 Skill 安装位置](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills)

### Windows AMD64 · PowerShell

```powershell
$skillDir = Join-Path $HOME '.agents/skills/hcs-terraform'
if (Test-Path -LiteralPath $skillDir) { throw "Skill directory already exists: $skillDir" }
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $skillDir) | Out-Null
Copy-Item -LiteralPath './skill' -Destination $skillDir -Recurse
& (Join-Path $skillDir 'bin/windows_amd64/hcs-tf.exe') doctor --json
```

### Linux AMD64 · Shell

```sh
skill_dir="$HOME/.agents/skills/hcs-terraform"
mkdir -p "$HOME/.agents/skills" &&
  test ! -e "$skill_dir" &&
  test ! -L "$skill_dir" &&
  cp -R ./skill "$skill_dir" &&
  "$skill_dir/bin/linux_amd64/hcs-tf" doctor --json
```

自检输出 `"status":"passed"` 后即可使用。离线验证需要允许本机回环通信，不需要 HCS 凭证。若 Codex 中尚未出现该 Skill，重启后再选用。

## 第一次使用

在 Codex 中选用 `$hcs-terraform`，然后输入下面的示例。

> 使用 HCS Terraform Skill。只在已经存在的生产 VPC 中新建一个应用子网，VPC ID 由我提供。先列出要创建和复用的资源，以及待确认的参数。确认后生成 `main.tf`、执行离线验证，并给我脚本和报告的路径。

Skill 交付脚本、测试和报告，实际部署由部署人员在目标 HCS 环境中复核。[三分钟了解方案](docs/overview.md) · [案例教程](docs/tutorial.md)

## 开发与维护

仓库的 `skill/` 是完整的安装目录。维护者运行发布构建时会更新这里的版本化二进制和离线资产，同时生成单平台归档供离线传递。[开发与发布](docs/development.md) · [技术文档](docs/README.md) · [项目许可证](LICENSE) · [第三方许可](THIRD_PARTY.md)
