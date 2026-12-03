# HCS Terraform Skill 技术文档

第一次使用，跟着[从一句需求到交付一个 web 子网](../skill/references/first-deployment.md)走一遍。想了解 Agent 如何把需求转成脚本，可以看[三分钟看懂 HCS Terraform Skill](overview.md)。

文档描述当前实现。目标环境为 Windows AMD64 和 Linux AMD64，固定 Provider 为华为 HCS 2.4.29。生成的部署 HCL 面向 Terraform 0.12.31，Skill 的离线 mock 验证使用包内 Terraform 1.17.1。

## 当前方案与实现

| 文档 | 内容 |
| --- | --- |
| [架构与技术栈](architecture.md) | 自包含方案、Go CLI 的职责、组件依赖与运行边界 |
| [资源目录与工程生成](catalog-and-generation.md) | Schema 来源、spec v1、HCL 生成及关联断言 |
| [离线验证与修复](validation-and-repair.md) | 镜像、双平台锁、mock plan、诊断与会话恢复 |
| [人工执行与离线故障诊断](../skill/references/online-feedback.md) | 原生 Shell 日志采集、Chat 反馈、代码修复与重新交付 |
| [构建、分发与验收](build-and-acceptance.md) | 开发与构建入口、包内布局、完整性和 M4 验收依据 |

## 使用与维护

- 想亲自运行命令时，使用[命令行案例教程](tutorial.md)练习生成、离线验证、复用既有 VPC 和修复错误关联。
- 安装命令见 [仓库 README](../README.md)，构建、参数和测试入口见 [开发与发布](development.md)。
- Agent 在客户环境中的操作流程见 [SKILL.md](../skill/SKILL.md)。输入与输出契约见 [spec v1](../skill/references/spec-v1.md) 和 [修复协议](../skill/references/repair-protocol.md)。
- `0.1.0-m4p` 的归档 SHA256、环境、用例和运行 ID 见 [历史 M4 验收报告](../reports/m4p-final-acceptance.md)。
- `0.1.0-m4q` 的归档摘要和部署脚本双平台验证见 [Terraform 0.12 兼容性记录](../reports/terraform-012-compatibility.md)。

## 历史设计

- [V1 模块设计与开发计划](superpowers/plans/2026-11-30-hcs-terraform-v1.md) 记录初始模块划分、里程碑和估算。
- [V1 审查修复计划](superpowers/plans/2026-11-30-hcs-terraform-v1-repairs.md) 记录当时的审查事项和执行顺序。
