# Windows 候选包 0.1.0-m4m 验收

2026 年 12 月 1 日，在 Windows AMD64 build 26300 上验收了源码提交 `84f6f83` 构建的 Windows ZIP。包内版本为 `hcs-tf 0.1.0-m4m`、Terraform 1.17.1 和 HCS Provider 2.4.29。归档大小为 61,539,263 bytes，SHA256 为 `2b91a8cbbc68388d46510ebb018ae020f29cd54ef6ad14c25154cd9f458e3765`，与 sidecar 一致。

在含中文和空格的路径解压，将包文件设为只读。从包外目录调用 CLI，省略 `--bundle`，并将子进程的 `PATH` 指向不存在的目录，允许 Terraform 与本地 Provider 通过回环通信。`version`、`doctor` 和 `catalog show` 均返回 0。核对了清单中全部 416 个载荷的 SHA256，以及归档中 388 条许可证引用。含清单在内的 417 个包文件在验收前后逐文件 SHA256 一致。

## 从原始需求开始的 Skill 验收

独立上下文的 Agent 使用 m4m 包内的 Skill、目录和 Provider 文档，从原始文本和 Mermaid 图分别编写 spec。镜像、规格、可用区和文本中的已有运维安全组保留为变量。文本还保留了深圳区域的待确认标识，并按 Provider 默认行为保留安全组默认规则。架构图验收补充了 VPC 名称、子网网关、入站来源和系统盘参数。两份工程均保留子网到 VPC、ECS 网卡到子网、ECS 到安全组的预期关系。

首版文本 spec 同时使用 `action` 和端口范围，真实 Terraform 在 `validate` 阶段返回 1，run ID 为 `88a570b236f90ea8b02add2b84684b75`。包内 Provider 文档说明了这两组参数的互斥关系。修正后的两个 spec 保留显式 TCP 端口和来源，使用文档中的端口范围写法。

| 输入 | 资源数 | 工程内引用数 | Windows mock plan | run ID |
| --- | ---: | ---: | --- | --- |
| 原始文本 | 5 | 4 | 1/1 通过 | `08775f2554cd7ef56e16fbfa5073726a` |
| Mermaid 架构图 | 6 | 5 | 1/1 通过 | `47ed28057c0359eecb2fca1825d805e6` |

## 审查问题复验

| 场景 | 候选包实测结果 |
| --- | --- |
| 外部 VPC 固定 ID 被替换 | 第一轮在 `test` 返回 1，恢复原 ID 后在同一会话第二轮返回 0。 |
| 子网绑定到另一个 VPC 输入变量 | 第一轮在 `test` 返回 1，恢复原绑定后在同一会话第二轮返回 0。 |
| 候选 spec 缺少子网 `cidr` | 第一轮在 `generate` 返回 1，报告保留缺失字段。补齐后在同一会话第二轮返回 0，最终交接包含两轮报告。 |
| 确认 spec 含未知字段 | 初始化在 `spec` 返回 1，交接原因是 `confirmed_expectation_failed`，保留的确认文件与原始输入 SHA256 一致。 |
| 子网 DNS 列表含两个相同地址 | 未修改的生成工程在 `test` 返回 0，mock plan 1/1 通过。 |
| 连续两轮提交相同的错误安全组集合 | 第二轮只换序并重复一个成员。两轮诊断指纹一致，第二轮以 `repeated_diagnostic_without_meaningful_change` 交接。 |
| 每轮都更换错误的安全组 | 三轮都返回 1，第三轮以 `round_limit_reached` 交接。 |

有轮次的交接逐条核对了 `report.json` 路径、`run_id` 和阶段。脚本、原始输入、spec、结果日志及报告保存在本机 `dist/m4m-windows-acceptance/`，最终报告目录为 `cli-case-57b5002d/`。源码完整回归使用真实固定版本运行时和 m4m 归档，`go test -mod=readonly -count=1 ./...`、`go vet -mod=readonly ./...` 与 `git diff --check` 均通过。

本次运行验收覆盖当前 Windows 宿主。m4m Linux 归档已通过摘要与许可证引用核对，运行验收待完成。独立干净 Windows 主机和真实 HCS 部署仍需单独验收。
