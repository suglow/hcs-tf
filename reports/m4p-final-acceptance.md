# M4 最终候选 0.1.0-m4p 验收

双平台的三个归档从干净提交 `ea71339` 构建。包内使用 Terraform 1.17.1 和 HCS Provider 2.4.29，保留 Provider 对应源码与第三方许可。原创 CLI、Skill 文档和示例采用 MIT，采用已确认的独立免费离线包交付方式。[分发许可复核](m4-distribution-license-review.md)

## 两项修复

| 问题 | 修复和源码回归 |
| --- | --- |
| P1 · 额外资源误判通过 | Windows 真实运行时先复现新增 TCP 443 规则仍通过。现在比较已核验的确认 spec 与候选资源地址集合。候选保留 TCP 80 并新增 TCP 443 时，在 `spec` 阶段返回 1 并报告新增地址。去掉额外规则后，同一会话第二轮的 mock plan 1/1 通过。 |
| P2 · 会话保存失败后无法重试 | 跨平台故障注入先复现保存失败后重试被轮次目录阻塞。排除故障后，下一次尝试在独立目录使用原轮次编号，旧报告保持原字节。同一会话的活动进程持有系统文件锁，并发调用收到工作区错误。 |

Windows 全量 Go 测试使用固定真实运行时，`go vet` 通过。Linux 在仅开放本机回环的命名空间通过两项定向回归和会话并发互斥用例。

## 归档

每包 417 个载荷文件，含 `release.json` 共 418 个文件。三个归档的逐文件摘要、sidecar、项目 MIT 和 388 条许可证引用均通过核验。相同二进制在两个独立输出目录重封包，结果均与最终归档逐字节一致。

使用最终包内公钥对 Terraform 和 HCS Provider 的 SHA256 清单重新离线验签，均得到 `GOODSIG` 和 `VALIDSIG`。两端包内的 Terraform 二进制与已验签官方 ZIP 的对应条目一致，Provider ZIP 与已验签 SHA256 一致，Provider 2.4.29 源码与固定来源摘要一致。[上游签名记录](../m0-poc/reports/upstream-signatures.md)

| 归档 | 字节数 | SHA256 |
| --- | ---: | --- |
| Windows AMD64 ZIP | 61549589 | `a64f5b207fb72f4b79bbd9eef32eeb36dfbda1d7a421f38fc10f9046f230ab30` |
| Linux AMD64 ZIP | 60180503 | `1ca9a9cccd6542be9ad0c0fca7220364fa2a223bea8111abdcdc6061361ff70d` |
| Linux AMD64 tar.gz | 57244597 | `9e12ab07aa62dcef0bd55d195afeec7e8f9b8d5f838af650fc4014d6e3d025e7` |

## 目标 Agent 从原始输入重新建模

独立上下文的目标 Codex Agent 使用最终 m4p Windows ZIP 内的 Skill、目录和 Provider 文档，分别从原始中文需求和 Mermaid 架构图重建 spec。文本保留深圳区域、镜像、规格、可用区以及既有运维组的输入变量。图示工程自行管理两个安全组。

| 原始输入 | mock plan | run ID |
| --- | --- | --- |
| 中文需求 | 1/1 | `88f74f6c5a3d6c56bda84bde20571d9b` |
| Mermaid 架构图 | 1/1 | `a354db47c808cee063ee7bb32b45e0fd` |

目标 Agent 还从最终包复验了 P1 拒绝和纠正、错绑 VPC 拒绝和恢复，以及第二轮重复诊断转人工。确认 spec、报告和交接摘要保存在 `runs/m4p-release-acceptance/agent-output/`。逐字节复核两份 spec 与 Windows Sandbox 输入相同，目标 Agent 使用的 417 个包内载荷符合清单摘要。

## 干净 Windows AMD64

全新 Windows Sandbox 来宾使用 Windows 11 Enterprise build 26100、原生 PowerShell 5.1，关闭网络及剪贴板共享。未发现网卡、默认路由或预装开发工具。来宾只接收最终 ZIP、两份最新独立 Agent spec 和验收脚本，用系统 tar 解压。包内 `version`、`doctor` 和目录查询通过。418 个只读安装文件的摘要在验收前后一致。

| 场景 | 结果 | run ID |
| --- | --- | --- |
| 文本 mock plan | 1/1 | `0bae5416799b6848673664f0a80878c6` |
| 架构图 mock plan | 1/1 | `d434b85a682500e92c690ffb42602be5` |
| P1 额外 TCP 443 规则 | `spec` 返回 1，移除后第二轮 1/1 | `ff2e32aaa2a2cc10a25bf92810c7a56e`、`6affb9ce39acb4d62fd9a036a114401e` |
| P2 保存故障 | 临时读锁阻止替换 `session.json`，命令退出 2。解除后重试使用原轮次号、返回 0，并保留首个计划报告的 SHA256 | 恢复轮次 `32557325d1903d00149896259d45799d` |

另复验了端口及 VPC 错绑的拒绝与恢复，以及重复错误第二轮转人工。记录位于 `runs/m4p-release-acceptance/sandbox/output/`。

## 干净 Linux AMD64

在 QEMU 10.2.1 启动的独立 Alpine 3.22.8 来宾使用 6.12.115-0-virt 内核。来宾无虚拟网卡和外部路由，仅启用本机回环，未预装 Python、Go、Terraform 或 Docker。通过只读输入传入最终 tar.gz 和两份确认 spec，确认 spec 的字节与 Windows Sandbox 输入一致。以非管理员账号和 `PATH=/nonexistent` 调用包内程序。

| 场景 | 结果 | run ID |
| --- | --- | --- |
| 文本 mock plan | 1/1 | `ac30360fae2c74198d2c7baf200696aa` |
| 架构图 mock plan | 1/1 | `24d77c65552f95b8aac3aaa344c818be` |
| P1 额外 TCP 443 规则 | `spec` 返回 1，报告未确认地址 `hcs_networking_secgroup_rule.extra_https` | `be4e18558c4d59074bef9fd6a4b0c24b` |
| P2 中断后重试 | 用含证据标记的遗留第二轮目录模拟中断。去除额外规则后在独立目录复用第二轮，mock plan 1/1，原目录标记保持原字节 | `4ea4926912687657417e3a5b5119c624` |

包内 `version`、`doctor` 和目录查询均通过。418 个安装文件的摘要在验收前后一致。[Linux 来宾串口记录](../runs/m4p-release-acceptance/alpine-serial.log) · [Linux 来宾原始报告](../runs/m4p-release-acceptance/alpine-results/)

## WSL 补充回归

同一 Linux tar.gz 在 WSL 的仅回环命名空间复验跨平台工程锁、固定和变量 VPC 错绑、缺少 CIDR 后纠正、重复错误早停、三轮上限及终态交接恢复。ZIP 与 tar.gz 的文件内容和权限一致。[WSL 运行记录目录](../runs/m4p-release-acceptance/wsl-results/)

## 发布状态

`0.1.0-m4p` 的 M4 技术验收完成。目标 Agent、干净 Windows 和独立 Linux 的验证均使用上表对应归档。[验收证据索引](m4-release-acceptance.json)

对外分发仍需发行方签收本版本的第三方再分发复核结论。真实 HCS 租户的 apply/destroy 属于单独的部署验收。
