# 架构与技术栈

HCS Terraform Skill 让支持执行本地程序的 Agent 将客户需求或架构图转为 Terraform 工程。用户确认关键资源关系后，Agent 运行包内工具做离线 mock plan，并交付工程及验证证据。客户侧只需对应平台的 Skill 包、可写工作目录及允许本机回环通信的执行环境。

```mermaid
flowchart LR
    Input["需求文本或架构图"] --> Agent["Agent 与 Skill 指令"]
    Agent -->|"查询类型和字段"| Catalog["包内 Provider Schema 与来源索引"]
    Agent -->|"提交 spec v1"| CLI["hcs-tf"]
    Catalog --> CLI
    CLI -->|"生成"| Project["HCL 工程、锁文件与断言"]
    Project -->|"临时副本"| Terraform["Terraform CLI"]
    Terraform -->|"本机镜像和回环"| Provider["HCS Provider Schema 与 mock"]
    Terraform -->|"诊断和测试计数"| CLI
    CLI -->|"报告或修复交接"| Agent
```

## Agent、Go CLI 与 Terraform 的职责

Agent 解释文本或由宿主识别的架构图，区分客户提供的值、推导的关系和待确认项。它以结构化 spec 调用 CLI，依据报告决定是否修改候选或交还人工。镜像、规格、可用区和既有资源 ID 可以作为待客户提供的输入变量。[Skill 工作流](../skill/SKILL.md)

Terraform CLI 负责 HCL 格式检查、镜像初始化、静态验证和测试执行。`hcs-tf` 封装这些现成能力，统一 Windows 和 Linux 的包路径发现、二进制选择、镜像配置、工作目录、输出协议和修复状态。它还读取 Provider Schema 生成工程，为每轮修复保存独立证据。同一套 Skill 指令因此可以调用一致的命令接口，客户侧只需要原生二进制和随包运行资产。[CLI 入口](../cmd/hcs-tf/main.go) · [运行环境](../cmd/hcs-tf/runtime.go)

## 技术栈与模块

| 层 | 技术 | 当前实现 |
| --- | --- | --- |
| 交互层 | Markdown、结构化 JSON | `skill/` 提供 Agent 指令及 spec 和修复契约。 |
| 原生程序 | Go 1.24.0 为模块版本下限，M4 候选使用 Go 1.27.4 | `cmd/hcs-tf/` 提供 `version`、`doctor`、`catalog`、`generate`、`validate` 和 `repair`。 |
| 目录与生成 | Terraform Schema JSON、HCL v2.24.0、go-cty v1.16.3 | `internal/catalog/` 读取固定目录，`internal/generate/` 检查 spec 并生成 HCL 和断言。 |
| 部署配置 | Terraform 0.12.31、HCS Provider 2.4.29 | 交付 `main.tf` 使用 0.12 的版本声明和 Provider 版本语法。 |
| 验证与修复 | Terraform 1.17.1、HCS Provider 2.4.29、Terraform Test、操作系统文件锁 | `cmd/hcs-tf/` 只在临时副本中适配部署版本和 Provider 声明，并管理子进程、报告和会话文件。`internal/repair/` 计算指纹与轮次决策。 |
| 构建与验收 | Go 交叉编译、PowerShell、ZIP、tar.gz、SHA256、SPDX | `build/` 调用 `cmd/hcs-release/`，由 `internal/release/` 组包并校验发行输入。 |

版本以 [go.mod](../go.mod)、[固定资产清单](../m0-poc/manifests/sources.json) 和 [M4 验收报告](../reports/m4p-final-acceptance.md) 为依据。

## 运行边界

发布包支持 Windows AMD64 与 Linux AMD64，默认按可执行文件位置定位包根。生成工程、工作副本、报告和修复会话放在包外可写位置，因此安装目录可以保持只读。客户机器可以在没有预装 Python、Go、Terraform、Provider 或 Docker 的情况下完成验收工作流。

离线验收面向受信任的本地 HCS 工程。Terraform 与 Provider 的本机回环通信是运行条件。mock plan 的结果覆盖受支持的配置和已编写的断言。租户权限、配额、镜像与规格可用性、网络策略及真实 `apply`、`destroy` 归入获准租户上的部署验收。[离线验证与修复](validation-and-repair.md)
