# HCS Terraform 发布候选 `0.1.0-m4k`

验收日期为 2026 年 11 月 30 日。候选包由 `build/release.ps1` 从提交 `6b33a6c` 生成，构建工具为 Go 1.27.4，运行输入固定为 Terraform 1.17.1、HCS Provider 2.4.29 和本地 Provider 镜像。该提交包含最终自审对集合成员数量、包内 Provider 锁错误分类和 SBOM 路径边界等修复，因此取代 `0.1.0-m4j` 作为当前候选。

## 归档

| 平台与格式 | bytes | SHA256 |
| --- | ---: | --- |
| Windows AMD64 ZIP | 61427887 | `439c81d2163054f06c1457765ef88a7d04b34a9d831ae6f945796cd513df0e81` |
| Linux AMD64 ZIP | 60046978 | `94810c4f7a1866c747def72d11b832d15587b5c6839303320edc6557fb9f0e1c` |
| Linux AMD64 tar.gz | 57111719 | `0b90e40239ff71f61a2ae7746ba1d47fe00f4944daf4dbad5129a881b2bcc8be` |

对应 sidecar 文件为：

```text
hcs-terraform_0.1.0-m4k_windows_amd64.zip.sha256
hcs-terraform_0.1.0-m4k_linux_amd64.zip.sha256
hcs-terraform_0.1.0-m4k_linux_amd64.tar.gz.sha256
```

三个 sidecar 均与文件实算 SHA256 一致。两个独立输出目录重复构建后，Windows ZIP、Linux ZIP 和 Linux tar.gz 的字节与 SHA256 均完全一致。

## 包内容

Windows ZIP、Linux ZIP 和 Linux tar.gz 均包含当前平台的 `hcs-tf` 和 Terraform 二进制、当前平台的 HCS Provider ZIP、固定版本 Provider 源码归档、完整 Provider Schema 目录、Skill 指令及 spec v1 参考、示例、来源清单、运行摘要、许可证和验证报告。

每个归档有 416 个条目，包内 `release.json` 记录 415 个载荷文件。`manifests/provider-lock.hcl` 包含 Windows 和 Linux 两个平台校验值，SHA256 为 `05cf691893583bc1333d7a914c2efc96ad3dbc5b3e07bb47f6d5e071275c5768`。Provider 初始化复用锁中的 `huaweicloud/hcs v2.4.29`，未访问外部 Registry。

第三方证据包含 SPDX 2.3 SBOM、`THIRD_PARTY_NOTICES.md`、许可证/NOTICE/PATENTS 原文和 `UPSTREAM_SOURCES.md`。SBOM 记录 312 个 SPDX 软件包、332 条依赖关系和 388 个许可证或声明文件。三归档内 388 条 `license-file` 引用均唯一解析，解包文件与 `m0-poc` 审计来源逐字节一致。

`hcs-tf` 原始源码的项目许可证仍为 `NOASSERTION`。发行方必须在对外发布前选择并加入项目许可证，并完成第三方许可证的最终法律审查。

## 归档与运行时检查

- Windows 宿主为 `WIN11VM`，Windows 10 Pro 26H2，build 26300.9974，AMD64。候选包解压到含中文和空格的独立目录并逐文件设为只读后从包外目录执行，包内 416 个文件的内容和大小在验收前后完全一致。
- Windows 包内 CLI 报告 `cli_version=0.1.0-m4k`、`platform=windows_amd64`、Terraform 1.17.1 和 HCS Provider 2.4.29。
- Windows 的 `doctor` 通过 Schema 阶段，`catalog show` 可读取 VPC、子网、安全组、安全组规则和 ECS 的完整 Schema 与源码位置。
- Linux tar.gz 仅使用 WSL2 Ubuntu 26.04.1 LTS 来宾自带的 `tar` 解开。Linux ZIP 与 tar.gz 均有 416 个条目，逐文件内容和权限比较一致，包内 CLI 和 Terraform 保持可执行权限。
- Linux 端在 `PATH=/nonexistent`、独立 `HOME`、只启用回环接口的网络命名空间中完成默认入口、`version`、目录查询、`doctor`、生成和 mock plan，run ID 为 `0625b668e05177ef6876d6a409b99e44`。环境输出为 `network_interfaces=1 external_routes=0`。
- 最终 Windows、Linux ZIP 和 Linux tar.gz 均通过归档内 SBOM 检查，结果为 388/388。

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
| 可修复第一轮 | `CLI validate --project repair-fixable/project-r1 --out repair-fixable/runs-r1 --json` | 1 |
| 可修复第二轮 | `CLI validate --project repair-fixable/project-r2 --out repair-fixable/runs-r2 --json` | 0 |
| 持续失败三轮 | `CLI validate --project repair-persistent/round-N/project --out repair-persistent/round-N/runs --json`，N 为 1 至 3 | 1，1，1 |
| 只读包复验 | `CLI generate ...` 后执行 `CLI validate ...` | 0 |

退出码 1 的每次运行都保留了 `report.json`、各阶段 stdout/stderr、失败文件和断言。Windows 文本与架构图报告、只读包报告、所有修复轮次报告以及 Linux 报告均保留在本机验收目录中。

## 文本与 Mermaid 架构图验收

Windows 包内 `SKILL.md` 分别从纯文本需求和 Mermaid 架构图形成 spec。两种输入均覆盖 VPC、子网、安全组与 ECS，镜像、规格和可用区保留为显式变量，租户已有安全组 ID 也保留为变量。

| 输入 | 资源 | 引用 | 变量 | `validate` 退出码 | 结果 |
| --- | ---: | ---: | ---: | ---: | --- |
| 文本需求 | 5 | 5 | 4 | 0 | 1/1 mock plan 通过 |
| Mermaid 架构图 | 6 | 5 | 3 | 0 | 1/1 mock plan 通过 |

文本路径的验证报告 run ID 为 `ec60f2fee615d94419ba2afb7d041b47`。架构图路径的 run ID 为 `052d6bd4868f0289c173c3ac1b5d0737`。随后在全部包文件只读时重跑版本、目录查询、`doctor`、生成和验证，run ID 为 `f924de2e67fb43b8fe01eef3d9d55b94`，结果仍为 1/1。

验收命令均直接使用包内 `bin/windows_amd64/hcs-tf.exe`，省略 `--bundle`，并从包外工作目录运行。原始输出、生成工程、各阶段文件和持久化报告保存在本机 `dist/m4k-acceptance-win/`，该目录按仓库约定不提交。

## 修复轮次

可修复场景保留架构图中的完整预期断言，第一轮 spec 遗漏 ECS 的 `admin.id` 安全组引用。`validate` 在 `test` 阶段返回 1，诊断指出集合必须恰好包含 2 个成员。第二轮只向源 spec 增加该引用并生成新目录，完整验证返回 0，结果为 1/1。

持续失败场景保留原始文本需求与预期断言，三轮 spec 均遗漏租户运维安全组的 `$var` 引用，只修改不相关的说明字段。每轮均先重新生成再运行完整验证，三次都在 `workspace`、`preflight`、`integrity`、`fmt`、`init` 和 `validate` 通过后于 `test` 阶段返回 1。诊断均为 `hcs_ecs_compute_instance.app_01.security_group_ids must contain exactly 2 requested element(s).`，因此第三轮后按上限交接，没有继续重复。

该结果验证了 Skill 描述的两轮可修复和三轮持续失败流程。轮次摘要、spec 摘要、验证报告路径和交接内容保存在本机 `dist/m4k-acceptance-win/repair-fixable/handoff.json` 与 `dist/m4k-acceptance-win/repair-persistent/handoff.json`。

## 早期 m4f Agent 验收

早期 m4f Agent 验收保留为历史记录。无历史上下文的目标 Agent 只按当时 Windows ZIP 内的 `SKILL.md` 和包内工具完成 `version`、`doctor`、目录查询、VPC＋子网生成与 mock 验证。生成结果为 2 个资源、1 个引用，验证结果为 1/1，且未修改包或跟踪工作区。禁用本机回环时 `doctor` 正确返回 2，允许回环后通过。

该历史结果不计入 m4k 的文本与架构图双输入验收。

## `0.1.0-m4j` 历史基线

`0.1.0-m4j` 是上一候选，由提交 `b8ff57b` 生成。Windows ZIP、Linux ZIP 和 Linux tar.gz 的大小分别为 61427863、60046313 和 57111591 bytes，SHA256 分别为 `9846f49111d540dc7ec73edb1a0857586c46735300f360b591a6e43e31425f5e`、`1a901599e89cb1f827006bee6b38463aff358a0d5d68cf806b95129a7fdd2a24` 和 `17f00f24e019b876d905c0465d8b5b09e548167beb16d3d92883e7497c485920`。该候选的 Windows 文本/Mermaid 验收和 WSL Linux 运行时验收均已通过，历史 run ID 记录在 `dist/m4j-acceptance-win/`。

m4j 之后的最终自审增加了空集合成员计数、包内 Provider 锁错误分类、SBOM 许可证文件目录约束和多属性 set 嵌套块回归，因此当前最终候选更新为 `0.1.0-m4k`。

## `0.1.0-m4i` 历史基线

`0.1.0-m4i` 保留为更早的修复前基线。三个历史归档各有 415 个条目和 414 个载荷文件，SBOM 中的 388 条 `license-file` 定位仍带 `m0-poc/` 源码树前缀，归档内解析数为 0。m4j 新增跨平台 Provider 锁和归档内 SBOM 校验后，总条目增至 416，载荷文件增至 415，m4k 沿用该包布局。

## 尚待发布验收

- 在全新独立 Windows AMD64 主机离线解压并重复同一流程。
- 在独立物理 Linux AMD64 主机或非 WSL 虚拟机中重复离线验收。
- 选择并加入项目许可证，完成第三方自动盘点和发行义务的正式法律审查。
- 使用获准的真实 HCS 租户完成权限、配额、镜像、规格、网络策略以及 apply/destroy 验收。

本地 mock plan 不证明租户权限、配额、镜像与规格可用性、网络策略或真实 apply 行为。Linux 运行时细节见 [Linux AMD64 运行时验收](linux-runtime-acceptance.md)。
