# HCS Terraform 历史候选 `0.1.0-m4l`

已完成 M4 验收的候选为 `0.1.0-m4p`，原创项目采用 MIT，按独立免费离线包交付。[m4p 验收及归档摘要](m4p-final-acceptance.md) · [许可复核](m4-distribution-license-review.md)

后续 `0.1.0-m4q` 已完成 Terraform 0.12.31 部署脚本专项验证。[兼容性验证及归档摘要](terraform-012-compatibility.md)

后续 Windows 审查修复及原始输入建模验收记录见 [Windows 候选包 0.1.0-m4m](windows-candidate-acceptance.md)。

本页历史候选 `0.1.0-m4l` 的验收日期为 2026 年 11 月 30 日。候选包由 `build/release.ps1` 从提交 `ba88085` 生成，构建工具为 Go 1.27.4，运行输入固定为 Terraform 1.17.1、HCS Provider 2.4.29 和本地 Provider 镜像。该候选包含集合语义、Provider 锁、诊断分类、报告持久化、独立确认断言、重复诊断早停、三轮上限和确认 spec 失败交接等修复，当时取代了 `0.1.0-m4k`。

## 归档

| 平台与格式 | bytes | SHA256 |
| --- | ---: | --- |
| Windows AMD64 ZIP | 61504687 | `0c08ffe332c9a5a87f0d3ae1905f1500c5144d34abb5a012b0491b41f68a00cc` |
| Linux AMD64 ZIP | 60133116 | `9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f` |
| Linux AMD64 tar.gz | 57194106 | `3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2` |

对应 sidecar 文件为：

```text
hcs-terraform_0.1.0-m4l_windows_amd64.zip.sha256
hcs-terraform_0.1.0-m4l_linux_amd64.zip.sha256
hcs-terraform_0.1.0-m4l_linux_amd64.tar.gz.sha256
```

三个 sidecar 均与文件实算 SHA256 一致。两个独立输出目录重复构建后，三个归档及其 sidecar 的长度、字节和 SHA256 均完全一致。

## 包内容

Windows ZIP、Linux ZIP 和 Linux tar.gz 均包含当前平台的 `hcs-tf` 和 Terraform 二进制、当前平台的 HCS Provider ZIP、固定版本 Provider 源码归档、完整 Provider Schema 目录、Skill 指令及 spec v1 参考、示例、来源清单、运行摘要、许可证和验证报告。

每个归档有 417 个条目，包内 `release.json` 记录 416 个载荷文件。`manifests/provider-lock.hcl` 包含 Windows 和 Linux 两个平台校验值，SHA256 为 `05cf691893583bc1333d7a914c2efc96ad3dbc5b3e07bb47f6d5e071275c5768`。Provider 初始化复用锁中的 `huaweicloud/hcs v2.4.29`，未访问外部 Registry。

第三方证据包含 SPDX 2.3 SBOM、`THIRD_PARTY_NOTICES.md`、许可证/NOTICE/PATENTS 原文和 `UPSTREAM_SOURCES.md`。SBOM 记录 312 个 SPDX 软件包、332 条依赖关系和 388 个许可证或声明文件。三个归档内 388 条 `license-file` 引用均唯一解析，解包文件与 `m0-poc` 审计来源逐字节一致。

`hcs-tf` 原始源码的项目许可证仍为 `NOASSERTION`。发行方必须在对外发布前选择并加入项目许可证，并完成第三方许可证的最终法律审查。

## 归档与运行时检查

- Windows 宿主为 `WIN11VM`，Windows 10 Pro 26H2，build 26300.9974，AMD64。候选包解压到含中文和空格的独立目录并逐文件设为只读后从包外目录执行，包内 417 个文件的内容和大小在验收前后完全一致。
- Windows 包内 CLI 报告 `cli_version=0.1.0-m4l`、`platform=windows_amd64`、Terraform 1.17.1 和 HCS Provider 2.4.29。
- Windows 的 `doctor` 通过 Schema 阶段，`catalog show` 可读取 VPC、子网、安全组、安全组规则和 ECS 的完整 Schema 与源码位置。
- Linux tar.gz 仅使用 WSL2 Ubuntu 26.04.1 LTS 来宾自带的 `tar` 解开。Linux ZIP 与 tar.gz 均有 417 个条目，416 个载荷文件的内容和权限逐文件一致，包内 CLI 和 Terraform 保持可执行权限。
- Linux 端在 `PATH=/nonexistent`、独立 `HOME`、只启用回环接口的网络命名空间中完成默认入口、`version`、目录查询、`doctor`、文本与架构图生成和两套 mock plan，同时执行全部修复状态机路径。环境输出为 `network_interfaces=1 external_routes=0`。
- Windows 与 Linux 的最终归档均通过归档内 SBOM 检查，结果为 388/388。

## 命令与退出码

以下命令均从包外工作目录执行，`CLI` 分别指向最终 Windows 包或 Linux tar.gz 中的 `bin/<platform>/hcs-tf`。所有成功路径均省略 `--bundle`，由可执行文件位置发现只读包根。

| 用途 | 命令模式 | 退出码 |
| --- | --- | ---: |
| 无条件默认入口 | `CLI` | 2，输出 usage 诊断 |
| 版本 | `CLI version --json` | 0 |
| 目录 | `CLI catalog show <type> --json` | 0 |
| 运行环境 | `CLI doctor --json` | 0 |
| 文本生成 | `CLI generate --spec spec-text.json --out project-text --json` | 0 |
| 文本验证 | `CLI validate --project project-text --out runs-text --json` | 0 |
| 架构图生成 | `CLI generate --spec spec-architecture.json --out project-diagram --json` | 0 |
| 架构图验证 | `CLI validate --project project-diagram --out runs-diagram --json` | 0 |
| 两轮可修复 | `repair init`，随后两轮 `repair run` | 0，1，0 |
| 第二轮重复诊断早停 | `repair init`，随后两轮 `repair run` | 0，1，1 |
| 三轮持续失败 | `repair init`，随后三轮 `repair run` | 0，1，1，1 |

退出码 1 的每次运行都保留了 `report.json`、各阶段 stdout/stderr、失败文件和断言。Windows 文本与架构图报告、所有修复轮次报告以及 Linux 报告均保留在本机验收目录中。

## 文本与 Mermaid 架构图验收

m4l 的 Windows 与 Linux 验收脚本从已保存的文本与 Mermaid 架构图 spec 开始，验证生成、mock plan 和修复流程。两种用例均覆盖 VPC、子网、安全组与 ECS，镜像、规格和可用区保留为显式变量，文本用例也把租户已有安全组 ID 保留为变量。

| 输入 | 资源 | 引用 | 变量 | Windows run ID | Linux run ID | 结果 |
| --- | ---: | ---: | ---: | --- | --- | --- |
| 文本需求 | 5 | 4 | 4 | `fedaaea0e11783a6233e0c7bfbaf729c` | `a1487b0556e1d4297f3ad9074b621ff1` | 1/1 mock plan 通过 |
| Mermaid 架构图 | 6 | 5 | 3 | `1e4f700932488c4012c86e989e76dc08` | `236a66154b04096476e19c3f99b9dc33` | 1/1 mock plan 通过 |

原始输出、生成工程、各阶段文件和持久化报告保存在本机 `dist/m4l-final-acceptance-win/`，该目录按仓库约定不提交。

## 修复轮次

两轮可修复场景先把客户确认的资源关系独立生成并验证为不可变断言。第一轮候选故意遗漏 ECS 的安全组成员，`repair run` 在 `test` 阶段返回 1，诊断指出集合必须恰好包含预期成员。第二轮恢复关系并生成新工程，完整验证返回 0，最终 `handoff.json` 为 `status=passed`。

早停场景的第二轮只修改说明，相同诊断指纹触发 `repeated_diagnostic_without_meaningful_change`。三轮持续失败场景在每轮都修改资源值，第三轮后按 `round_limit_reached` 交接。两套 handoff 均保留原始 intent、确认 spec、确认断言摘要、每轮 spec、生成结果、验证摘要、诊断指纹和 meaningful-change 决策。

每轮 validation report 路径和 `run_id` 同时记录在 `handoff.json` 对应轮次中。验收脚本逐轮确认报告文件可读，且报告内 `report` 路径与 `run_id` 和 handoff 完全一致。确认 spec 自身无法生成时也会持久化 `session.json` 与 `handoff.json`，状态为 `confirmed_expectation_failed`。

## 早期 m4f Agent 验收

早期 m4f Agent 验收保留为历史记录。无历史上下文的目标 Agent 只按当时 Windows ZIP 内的 `SKILL.md` 和包内工具完成 `version`、`doctor`、目录查询、VPC＋子网生成与 mock 验证。生成结果为 2 个资源、1 个引用，验证结果为 1/1，且未修改包或跟踪工作区。禁用本机回环时 `doctor` 正确返回 2，允许回环后通过。

该历史结果不计入 m4l 的文本与架构图双输入验收。

## `0.1.0-m4k` 历史基线

`0.1.0-m4k` 由提交 `6b33a6c` 生成，三个归档各有 416 个条目和 415 个载荷文件。其持续失败脚本在第二轮已出现相同诊断且 spec 无实质变化，却继续到第三轮，因此其修复交接结果已废止。历史文件保留在本机 `dist/m4k-acceptance-win/`，仅用于追溯。

## `0.1.0-m4j` 历史基线

`0.1.0-m4j` 是更早候选，由提交 `b8ff57b` 生成。Windows ZIP、Linux ZIP 和 Linux tar.gz 的大小分别为 61427863、60046313 和 57111591 bytes，SHA256 分别为 `9846f49111d540dc7ec73edb1a0857586c46735300f360b591a6e43e31425f5e`、`1a901599e89cb1f827006bee6b38463aff358a0d5d68cf806b95129a7fdd2a24` 和 `17f00f24e019b876d905c0465d8b5b09e548167beb16d3d92883e7497c485920`。

## `0.1.0-m4i` 历史基线

`0.1.0-m4i` 保留为更早的修复前基线。三个历史归档各有 415 个条目和 414 个载荷文件，SBOM 中的 388 条 `license-file` 定位仍带 `m0-poc/` 源码树前缀，归档内解析数为 0。m4j 新增跨平台 Provider 锁和归档内 SBOM 校验后，总条目增至 416，载荷文件增至 415，m4l 因新增修复会话证据增至 417 和 416。

## m4l 验收时的待办

- 在全新独立 Windows AMD64 主机离线解压并重复同一流程。
- 在独立物理 Linux AMD64 主机或非 WSL 虚拟机中重复离线验收。
- 选择并加入项目许可证，完成第三方自动盘点和发行义务的正式法律审查。
- 使用获准的真实 HCS 租户完成权限、配额、镜像、规格、网络策略以及 apply/destroy 验收。

本地 mock plan 不证明租户权限、配额、镜像与规格可用性、网络策略或真实 apply 行为。Linux 运行时细节见 [Linux AMD64 运行时验收](linux-runtime-acceptance.md)。
