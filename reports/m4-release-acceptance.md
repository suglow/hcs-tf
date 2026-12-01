# M4 发布验收记录

2026 年 12 月 1 日验收候选 `0.1.0-m4n`。二进制构建自 `e1e0574`，包含 Terraform 1.17.1、HCS Provider 2.4.29 和同版本 Provider 源码。Windows ZIP、Linux ZIP 和 Linux tar.gz 各有 416 个载荷。三个归档均通过 sidecar、`release.json` 逐文件 SHA256 和 388 条 SBOM 许可证文件引用核验。用相同的已构建二进制在两个独立目录重新打包，两组输出均与原归档逐字节一致。[候选归档摘要](m4n-candidate-acceptance.md#归档及发布状态) · [上游签名记录](../m0-poc/reports/upstream-signatures.md)

从候选包提取两份上游 SHA256 清单、公钥与签名，在隔离密钥环离线复验。Terraform 和 HCS Provider 均得到 `GOODSIG` 与 `VALIDSIG`，实际签名指纹与上游验签记录一致。GnuPG 提示 HashiCorp 密钥环中另一个签名子钥已过期，当前清单使用仍在有效期内的子钥。候选包内的 Provider ZIP、Terraform 二进制和 Provider 源码摘要均与既有固定来源核对记录一致。

## Windows 目标 Agent

在当前 Windows AMD64 build 26300 宿主上，以独立上下文启动 Codex。输入为原始中文需求、Mermaid 架构图和只读解压包。Agent 从包内 `SKILL.md` 开始查询目录并独立建模。两个工程都将镜像、规格和可用区留作变量，文本工程还将深圳 region 和既有运维安全组留作变量。图示工程自行管理 `web` 和 `admin` 两组。验收补充确认了文本工程保留 Provider 默认安全组规则。默认沙箱阻断 Provider 回环时 `doctor` 返回 2，经允许使用本机回环后通过。包内 417 个文件保持完整。

| 场景 | Windows 结果 | run ID |
|---|---|---|
| 从文本生成 | mock plan 1/1 | `1be1ba3f618d5dbd7e12f703d00ec55c` |
| 从图生成 | mock plan 1/1 | `69393c52615dd74cb47eef505decbbc4` |
| 确认 TCP 80，候选改为 443，再恢复 80 | 错误轮返回 1，恢复轮返回 0 | `507ede97ae9f70d6d47ed0db5f27a93d`、`32ade654960785ecb524792a6a5fc23c` |
| 子网错连 VPC，再恢复原关联 | 错误轮返回 1，恢复轮返回 0 | `2c206dfcb2a671ec5a28753fcf156812`、`49654e453cca205c033b2b7d42ce1bb6` |
| 重复提交同一错误 | 第二轮以 `repeated_diagnostic_without_meaningful_change` 交接 | `094a2df2f6310f307d7d9a112cca0929`、`4e595805fe6c6415658f915e8e9fa813` |

本机源报告、阶段日志和交接索引位于 `runs/m4-release-acceptance/agent-output/`。

另用系统 PowerShell 5.1 和 `tar.exe` 从同一 ZIP 在短路径解包，复跑两套正向用例和三条修复路径，结果与目标 Agent 验收一致。在较深的工作区目录中，PowerShell 5.1 的解包或读写文件属性会遇到长路径问题。干净主机可使用短路径完成验收。开发宿主日志位于 `runs/m4-release-acceptance/windows-native-results/`。

## 独立 Windows Sandbox 来宾

2026 年 12 月 1 日使用新建的 Windows Sandbox 运行验收。来宾为 Windows 11 Enterprise AMD64 build 26100，账户为 `WDAGUtilityAccount`，使用系统 PowerShell 5.1.26100.9818。WSB 配置关闭网络和剪贴板共享，仅映射只读输入目录和专用报告输出目录。来宾没有网卡或默认路由，启动时未找到 Python、Go、Terraform、Docker 或 `hcs-tf`，Provider 通过本机回环完成握手。[微软 Windows Sandbox 配置](https://learn.microsoft.com/en-us/windows/security/application-security/application-isolation/windows-sandbox/windows-sandbox-configure-using-wsb-file)

在来宾本地用系统 `tar.exe` 解开最终 Windows ZIP，将安装文件设为只读，从包外目录运行并将 `PATH` 指向不存在的目录。包内 `version`、`doctor` 和目录查询均通过。来宾核对的归档 SHA256 为 `90399334e1d72ad8f58fe503dc266f7c0ef2eea5a4b15707425681acaf187dff`，417 个安装文件的摘要前后一致。

| 场景 | 干净 Windows 结果 | run ID |
|---|---|---|
| 从目标 Agent 的文本 spec 生成 | mock plan 1/1 | `8d58539e989e0e0031a1a4107f21006f` |
| 从目标 Agent 的架构图 spec 生成 | mock plan 1/1 | `095817cf86b3db9c075eaeda12af86d7` |
| 确认 TCP 80，候选改为 443，再恢复 80 | 在 test 失败，纠正后通过 | `a919cd65f11d94592cd2d050307796cf`、`fddd57e09b097a78a9ec71f27db08a1e` |
| 子网错连 VPC，再恢复原关联 | 在 test 失败，纠正后通过 | `3e16fb79adbc94eae44f7d5d2f3859fa`、`c6aa08a09690d3c60ed721f6c537fafa` |
| 重复提交错连 VPC | 诊断指纹一致，第二轮以 `repeated_diagnostic_without_meaningful_change` 交接 | `e509b091819f36e75eb2b4b5ad82f6c4`、`7f8237e078f95d6cc13c8eeb95b969a5` |

WSB 配置、来宾环境、控制台记录与原始报告已保存到 `runs/m4-windows-sandbox/clean/`。报告从来宾复制到宿主，保留原始的来宾路径。宿主按相对路径复核了六个修复轮次的报告、退出码和 run ID。

## 独立 Alpine Linux 来宾

以 QEMU 10.2.1 软件模拟启动官方 Alpine 3.22.8 x86_64 虚拟机镜像，来宾使用独立的 `6.12.115-0-virt` 内核。镜像 SHA256 为 `93ccf2243ee4fc19c78063774f92ff3d328390bae76bda5bfeaf42db46ce5059`。虚拟机没有网卡，启动后仅启用回环，系统中没有 Python、Go、Terraform 或 Docker。使用系统 `tar` 解开候选 tar.gz，将安装目录设为只读，以 UID 65534 和 `PATH=/nonexistent` 运行包内 CLI。Linux 用例使用本轮 Windows 目标 Agent 生成的两份确认 spec。[Alpine 官方镜像目录](https://dl-cdn.alpinelinux.org/alpine/v3.22/releases/x86_64/)

| 场景 | Linux 结果 | run ID |
|---|---|---|
| 跨平台使用文本 spec | mock plan 1/1 | `3b55af1e0cd7d1e01869b56e7bbd17ee` |
| 跨平台使用架构图 spec | mock plan 1/1 | `9f04d714d648cf3fcb9396b882c4a6ab` |
| 确认 TCP 80，候选改为 443，再恢复 80 | 错误轮返回 1，恢复轮返回 0 | `58a46e90788cf7da4e9e8fe8b1a6258c`、`30931e78e6e6645b0d1fc78fb269579d` |
| 重复提交错连 VPC | 两轮均在 test 返回 1，第二轮以 `repeated_diagnostic_without_meaningful_change` 交接 | `0636ed57f79e49d457a1e1088f73e574`、`90ad565e4cab9d71940b1406bc1ac169` |

`version`、`doctor` 和目录查询均通过，417 个安装文件的摘要前后一致。两次准备运行中分别修正了串口终端及 tar 输入取件，随后延长软件模拟的验收窗口。正式运行的串口日志和完整输出位于 `runs/m4-release-acceptance/alpine-serial.log` 和 `runs/m4-release-acceptance/alpine-results/`。

## 发布签收状态

候选 `0.1.0-m4n` 已完成 M4 技术验收，覆盖目标 Agent、独立 Windows Sandbox 和独立 Alpine 来宾。后续项目 MIT 许可证选择及第三方再分发复核另见分发审查记录。[分发许可复核](m4-distribution-license-review.md)

真实 HCS 账户权限、配额及部署行为按设计进入单独的租户部署验收。

## 证据校验

本报告保留 `m4n` 的目标 Agent 和两个独立来宾证据。`reports/m4-release-acceptance.json` 跟踪当前候选的归档 SHA256 和两平台的 mock plan。运行 `TestCurrentCandidateAcceptanceEvidence` 时，`HCS_TF_TEST_CURRENT_CANDIDATE_DIR` 指向归档目录，`HCS_TF_TEST_ACCEPTANCE_RUNS` 指向本机 `runs/` 根目录，可核对归档本体、sidecar、版本、平台和报告 run ID。[当前候选复验](m4-distribution-license-review.md)

## 免费分发的权属确认

- Terraform CLI 归档附带固定版本的 BUSL 1.1 和 Additional Use Grant。发行方需用实际的免费交付方式确认其适用范围及许可证展示方式。[Terraform 1.17.1 许可证](https://github.com/hashicorp/terraform/blob/v1.17.1/LICENSE) · [HashiCorp 许可 FAQ](https://www.hashicorp.com/en/license-faq)
- HCS Provider 包内含 MPL 文本、上游声明和 2.4.29 对应源码。对外渠道需保留许可证及源码取得说明。[HCS Provider 2.4.29](https://github.com/huaweicloud/terraform-provider-hcs/releases/tag/v2.4.29) · [MPL 2.0 第 3 节](https://www.mozilla.org/en-US/MPL/2.0/#distribution-of-executable-form)
- 本报告所涉 `m4n` 三个归档的 SPDX 文件将 `hcs-tf` 项目许可证标为 `NOASSERTION`。后续新候选记录已确认的 MIT 许可证和交付模式。[分发许可复核](m4-distribution-license-review.md)
