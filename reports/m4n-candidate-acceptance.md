# HCS Terraform 候选包 0.1.0-m4n 验收

2026 年 12 月 1 日，从干净的源码提交 `e1e0574` 构建候选包。Windows AMD64 和 WSL2 Ubuntu AMD64 均从最终归档运行包内的 Terraform 1.17.1 和 HCS Provider 2.4.29。测试从包外工作目录调用 CLI，省略 `--bundle`，将 `PATH` 指向不存在的目录。WSL 进程以 UID 65534 运行，网络命名空间内只有回环接口。

## 五项修复

| 审查问题 | 候选包实测 |
|---|---|
| 已确认 TCP 80，候选改为 443 | 两端均在 `test` 返回 1，诊断点名 `port_range_min` 和 `port_range_max`。在同一会话恢复 80 后，第二轮均返回 0，mock plan 1/1 通过。Windows 源码集成测试还验证了修改入站来源、改绑 ECS 镜像变量，以及等价数值输入。 |
| 终态交接文件写入失败 | 两端在交接路径设置临时目录以触发真实写入错误。首轮返回 2。移除障碍、用原输入重试后返回 0，交接文件与之前保存的会话记录逐字节一致，仍只有一轮。 |
| 重复提交缺少多个字段的相同输入 | 两端第一轮均在 `generate` 返回 1。第二轮保留相同诊断指纹，以 `repeated_diagnostic_without_meaningful_change` 交接。 |
| 输出位置故障被归为工程错误 | Windows 用普通文件作父目录，Linux 指定只读安装目录，均返回 `workspace` 和退出码 2。Linux 另对单次进程限制文件大小，`generate`、`repair init` 和 `repair run` 均在生成文件时返回 2，两个修复入口均保存 `runtime_failure` 交接记录。 |
| 目录遗漏安全组规则字段冲突 | 两端 `catalog show hcs_networking_secgroup_rule` 均返回 `action` 与 `port_range_min/max` 的互斥说明，并指向 2.4.29 包内文档。提交冲突配置，真实 Provider 在 `validate` 返回 1。 |

## 回归证据

沿用 m4m 验收中已从原始需求文本和 Mermaid 图确认的两份 spec，重新生成并验证工程。两端还复验了固定 VPC ID 错绑、VPC 变量错绑、缺少 CIDR 后纠正、无效确认输入、重复 DNS、无序安全组集合的提前交接，以及持续失败的三轮上限。

| 平台 | 文本 mock plan | 架构图 mock plan | TCP 443 失败轮次 | 恢复 TCP 80 通过轮次 |
|---|---|---|---|---|
| Windows | `08b122d8ab446f89777d1d4511ed11dd` | `c144cfe6ceb6e4e2a2167120321f2c83` | `2dabe78ddeb180ae1a2c4e30280bd524` | `fa07c9784e3ab3ae8b59cf835e062b7c` |
| WSL Linux | `446b166f918bcccb629728471213c69a` | `282a7c7fa7f445a34cc1572300de48e6` | `8963f726f6c095369e3b3625fbd6e541` | `1d19f8164ce34fed435c98df5a86d77e` |

Windows 原始日志在本地 `runs/m4n-acceptance/windows-3251b39e/out/`，Linux 日志在 `runs/m4n-acceptance/linux-results/`。需要重现端口回归时，可用仓库的 `examples/spec-v1-secgroup-ecs.json` 初始化确认会话，仅修改候选的两个端口为 443，再分别提交修改版和原版。已有 m4m 会话如提示确认断言版本不同，应从保存的确认 spec 在新目录初始化。

## 归档及发布状态

| 归档 | 字节数 | SHA256 |
|---|---:|---|
| Windows AMD64 ZIP | 61542303 | `90399334e1d72ad8f58fe503dc266f7c0ef2eea5a4b15707425681acaf187dff` |
| Linux AMD64 ZIP | 60174385 | `b5de83cdc412857cb4b5ddc0c9a7fbc0a75ade8a6f7e9bc440efb9a8f785770b` |
| Linux AMD64 tar.gz | 57235096 | `467cf19c7bf820746c0eca588d7a59d54b22da4fbbbb76d26c3d93c54f8a0d08` |

三个归档的 SHA256 均匹配随附摘要。两种 Linux 归档的逐文件内容和权限一致。两端各 417 个安装文件在验收前后摘要一致。Windows 完整回归 `go test -mod=readonly -count=1 ./...` 和 `go vet -mod=readonly ./...` 均通过。完整回归启用了固定版本的真实运行时，并逐归档核验了 SBOM 的 388 条许可证文件引用。

本轮验证范围为本地 mock plan。后续在独立 Windows Sandbox 和 Alpine Linux 来宾上的验收与发行状态见 [M4 发布验收](m4-release-acceptance.md)。真实 HCS 租户的权限、配额与部署行为留待租户验收。
