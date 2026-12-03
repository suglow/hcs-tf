# HCS Terraform Skill 开发与发布

`hcs-tf` 基于版本化 `spec.json` 生成 HCS Terraform 工程，支持 Windows AMD64 与 Linux AMD64。生成的部署 HCL 面向 Terraform 0.12.31 与华为 HCS Provider 2.4.29。Skill 用包内 Terraform 1.17.1 和相同 Provider 执行离线 mock 验证。

原创 CLI、Skill 文档和示例采用 MIT，产品按独立免费离线包交付。包内上游组件沿用各自许可证。[项目许可证](../LICENSE) · [第三方许可索引](../THIRD_PARTY.md)

想快速了解如何从文字或架构图得到可复核的脚本，可以先看 [三分钟看懂 HCS Terraform Skill](../docs/overview.md)。动手练习见 [案例教程](../docs/tutorial.md)，技术细节见 [文档索引](../docs/README.md)。

## 开发与运行

开发机使用 Go 1.24 或以上。运行时使用已组装包的 `bundle/` 和 `manifests/`。在本工作区，`m0-poc/` 已包含这些资产。新克隆可将 M0 ZIP 解压到该目录，或按 `m0-poc/manifests/sources.json` 下载固定归档并运行 `m0-poc/scripts/prepare-bundle.ps1 -Downloads <目录>`。构建工具链和大体积运行文件放在 Git 之外。

在 Windows 项目根目录执行：

```powershell
go build -o ./dist/hcs-tf.exe ./cmd/hcs-tf
./dist/hcs-tf.exe doctor --bundle ./m0-poc --json
./dist/hcs-tf.exe generate --bundle ./m0-poc --spec ./examples/spec-v1-vpc-subnet.json --out ./runs/vpc-subnet --json
./dist/hcs-tf.exe validate --bundle ./m0-poc --project ./runs/vpc-subnet --out ./runs --json
./dist/hcs-tf.exe validate --bundle ./m0-poc --project ./m0-poc/fixtures/subnet --out ./runs --json
```

Linux 对应命令为：

```sh
go build -o ./dist/hcs-tf ./cmd/hcs-tf
chmod +x ./m0-poc/bundle/bin/linux_amd64/terraform
./dist/hcs-tf doctor --bundle ./m0-poc --json
./dist/hcs-tf generate --bundle ./m0-poc --spec ./examples/spec-v1-vpc-subnet.json --out ./runs/vpc-subnet --json
./dist/hcs-tf validate --bundle ./m0-poc --project ./runs/vpc-subnet --out ./runs --json
./dist/hcs-tf validate --bundle ./m0-poc --project ./m0-poc/fixtures/subnet --out ./runs --json
```

`--bundle` 指向同时包含 `bundle/` 和 `manifests/` 的包根目录。发布包中的 `bin/<platform>/hcs-tf` 默认从自身位置向上两级定位包根，因此可从任意工作目录省略该参数。显式值始终优先，只有运行包外开发构建时才需要指向开发资产。Windows 需要允许 Terraform 与 Provider 通过本机回环通信。验证使用受信任的本地 HCS 工程、固定 Provider、默认 mock 和显式 plan，用例可放在根目录或 `tests/`。本阶段支持扁平模块，模块调用、额外 Provider 和 tfvars 文件会收到范围诊断。

`validate` 将源文件复制到临时目录。遇到生成器使用的 Terraform 0.12 部署声明时，仅在副本中适配为 Terraform 1.17.1 的版本和 Provider 来源声明，再执行格式检查、本地镜像初始化、静态验证和 mock 测试。每次运行使用独立报告目录。stdout 返回 JSON，`report` 指向持久化摘要，同目录保存各阶段 Terraform 的 stdout 和 stderr。报告包含唯一 `run_id`、CLI/Terraform/Provider 版本、平台、有序阶段状态、退出码、耗时、原始诊断和资源地址，Agent 可据此区分可修复工程错误与运行环境故障。退出码 0 表示全部预期用例通过，1 表示工程或测试失败，2 用于参数、运行包及环境故障。

## 受控修复轮次

`repair` 把客户已确认的资源关系保存为独立验收依据。先提供一份包含全部已确认关系的 `confirmed-spec.json`，再提交每轮候选 spec。初始化会生成并验证确认工程，保存其测试及摘要。每个后续轮次重新生成候选工程，但不采用候选工程自行生成的断言，而是复制确认工程中的不可变测试后执行完整验证。

```powershell
./dist/hcs-tf.exe repair init --bundle ./m0-poc --expected-spec ./confirmed-spec.json --intent "应用子网必须属于边界 VPC" --out ./runs/repair-session --json
./dist/hcs-tf.exe repair run --bundle ./m0-poc --session ./runs/repair-session --spec ./candidate-r1.json --json
./dist/hcs-tf.exe repair run --bundle ./m0-poc --session ./runs/repair-session --spec ./candidate-r2.json --json
```

`session.json` 记录确认 spec 和断言摘要、每轮 spec 摘要、语义指纹、诊断指纹、实质性修改判断、生成结果和验证证据。`handoff.json` 在通过或交接时生成。第二轮重复相同诊断且没有实质语义变化时提前以 `repeated_diagnostic_without_meaningful_change` 交接；三轮均有实质修改但第三轮仍失败时以 `round_limit_reached` 交接。运行环境故障以 `runtime_failure` 交接。详细契约见 [修复协议](../skill/references/repair-protocol.md)。

## 离线目录查询

将以下命令中的 `hcs-tf` 换为当前平台程序的路径。目录查询读取固定版本的包清单和 Schema，无需启动 Terraform 或连接 HCS。

```sh
hcs-tf catalog list --bundle ./m0-poc --json
hcs-tf catalog show hcs_vpc_subnet --bundle ./m0-poc --json
hcs-tf catalog show hcs_vpc_subnet --kind data-source --bundle ./m0-poc --json
hcs-tf catalog show hcs_ecs_compute_instance --bundle ./m0-poc --json
```

`list` 按名称排序，分别返回 198 个资源和 80 个数据源。`show` 默认查询资源。结果中的 `schema` 保留 Terraform 导出的必填、可选、计算属性和嵌套块。所有类型都有指向导出文件的 JSON Pointer；VPC、子网、安全组、安全组规则和 ECS 的首批条目还给出源码归档内的文档及 Go 文件路径。`notes` 收录有出处的补充约束，例如子网 CIDR 的范围和两种 ECS 安全组参数的互斥关系。未知类型返回退出码 1，参数错误、版本不匹配或目录摘要校验失败返回 2。

## 运行测试

```powershell
$env:HCS_TF_TEST_PACKAGE = (Resolve-Path ./m0-poc).Path
go test -count=1 -v ./...
go vet ./...
```

```sh
HCS_TF_TEST_PACKAGE="$(pwd)/m0-poc" go test -count=1 -v ./...
go vet ./...
```

未设置 `HCS_TF_TEST_PACKAGE` 时，测试框架会标记真实 Terraform 集成用例为跳过。迭代验收应检查详细输出并运行集成用例。

## 生成工程

`generate` 读取 Schema 版本 1 的 JSON，校验固定 Provider 2.4.29 中的资源类型和顶层属性，然后原子创建新目录。已有路径不会被覆盖。输出包含 0.12 部署用的 `main.tf`、离线验证用的 `mock.tftest.hcl` 和 `.terraform.lock.hcl`、`generation-report.json` 及人工复核说明。相同输入按稳定顺序产生相同文件内容。

```json
{
  "schema_version": 1,
  "name": "edge-network",
  "resources": [
    {
      "logical_id": "edge",
      "type": "hcs_vpc",
      "arguments": {
        "name": "edge",
        "cidr": "10.40.0.0/16"
      }
    },
    {
      "logical_id": "application",
      "type": "hcs_vpc_subnet",
      "arguments": {
        "name": "application",
        "cidr": "10.40.1.0/24",
        "gateway_ip": "10.40.1.1",
        "vpc_id": {
          "$ref": "edge.id"
        }
      }
    }
  ]
}
```

`$ref` 接受 `{"$ref":"<logical_id>.id"}` 形式并生成 Terraform 引用和 mock 断言，可用于顶层属性、对象或 map 值、集合元素和嵌套块属性。列表或集合断言同时检查成员数量，额外成员会失败；set 嵌套块按 Provider Schema 生成可验证的投影路径。`variables` 用 `{"$var":"<name>"}` 引用，生成必填 Terraform 变量；当前支持 `string`、`number`、`bool`、`list(string)`、`set(string)` 和 `map(string)`。`blocks` 按 Provider Schema 的 `list`、`set` 或 `single` 嵌套类型生成重复块。

生成器拒绝未知资源、未知或只读属性、缺失必填属性、未知或缺失的必填块、超出数量的重复块、重复逻辑 ID、悬空引用和未知变量。每个资源获得独立的 plan 阶段 mock ID。多 VPC、多子网和多安全组场景中的集合或嵌套块错误关联会令测试失败。完整输入见 [VPC＋子网示例](../examples/spec-v1-vpc-subnet.json) 和 [安全组＋ECS 示例](../examples/spec-v1-secgroup-ecs.json)。

2026-11-30 的 M1 首批回归使用 Go 1.27.4 构建，两端均执行了 15 个测试场景。Windows 使用当前主机及获准的本机回环连接；Linux 使用仅有回环接口的 Alpine AMD64 来宾。两端都另行运行了编译后的 `doctor` 和子网 `validate` 命令。测试覆盖现有两个黄金工程、字段位置诊断、断言失败和执行前拒绝隐式 apply。全新 Windows 发行包和客户 Agent 的安装流程留待后续验收。

## 构建发布候选

开发机在项目根目录执行：

```powershell
./build/release.ps1 -Version 0.1.0-m4s -OutputDirectory ./dist/releases-m4s
```

脚本先运行 `TestReleaseGate` 发布验收，再交叉编译两个平台并生成归档及 SHA256 文件。用例覆盖缺少 ECS 规格、修复改变批准绑定或添加配置、默认值漂移、同一 VPC 的跨分组子网重叠。修复用例使用 `m0-poc` 内固定的 Terraform 与 HCS Provider。任一用例失败即结束本次构建。下方命令用于本地诊断低层构建与打包，发布候选从上述脚本生成。

```powershell
$releaseVersion = '0.1.0-m4s'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -ldflags "-X main.Version=$releaseVersion" -o ./dist/windows_amd64/hcs-tf.exe ./cmd/hcs-tf
$env:GOOS = 'linux'
go build -ldflags "-X main.Version=$releaseVersion" -o ./dist/linux_amd64/hcs-tf ./cmd/hcs-tf
$env:GOOS = 'windows'
go build -o ./dist/hcs-release.exe ./cmd/hcs-release
./dist/hcs-release.exe --workspace . --out ./dist/releases --platform windows_amd64 --version $releaseVersion --json
./dist/hcs-release.exe --workspace . --out ./dist/releases --platform linux_amd64 --version $releaseVersion --json
```

发布工具会检查 CLI 是目标平台的 AMD64 格式，错配时不会生成归档。每个包只在 `bin/<platform>/` 中放当前平台的 CLI，在 `bundle/bin/<platform>/` 和 Provider 镜像中放当前平台的固定运行时，并包含 `SKILL.md`、spec 参考、示例、198/80 项目录、HCS Provider 2.4.29 源码归档、上游许可证、来源清单、兼容性及许可证报告。`manifests/upstream/` 还携带 Terraform 与 Provider 的官方 SHA256 清单、分离签名、公钥和验签报告。Linux 同时生成 ZIP 和系统 `tar` 可直接解开的 `.tar.gz`，Windows 生成 ZIP。`release.json` 记录包内逐文件 SHA256。归档使用固定时间戳和排序后的条目，同一输入可重复生成相同字节。

已完成 M4 验收的 `0.1.0-m4p` 在修复会话中拒绝未确认的资源，并支持保存故障后的原轮次重试。后续 `0.1.0-m4q` 将部署脚本切换到 Terraform 0.12.31，离线 mock 继续使用 Terraform 1.17.1。[m4p 验收](../reports/m4p-final-acceptance.md) · [MIT 分发复核](../reports/m4-distribution-license-review.md)

上一候选 `0.1.0-m4m` 的文本与架构图建模记录见 [Windows 候选包验收](../reports/windows-candidate-acceptance.md)。

2026-11-30 的双平台候选 `0.1.0-m4l` 由该脚本从提交 `ba88085` 生成，包含独立确认 spec、重复诊断早停、三轮上限、不可变断言、每轮 validation report 路径与 `run_id` 持久化，以及确认 spec 无法生成时的正式 handoff。三个归档各有 417 个条目，`release.json` 分别记录 416 个载荷文件。包内 SPDX 2.3 SBOM 覆盖 312 个软件包、332 条依赖关系和 388 个许可证或声明文件，388 条 `license-file` 引用均在各自归档内唯一解析。跨平台 Provider 锁包含 Windows 与 Linux 两个 `h1` 校验值。两次独立构建的三个归档逐字节一致。

Windows ZIP 解压到含中文和空格且全部文件设为只读的目录后，包内 417 个文件在验收前后保持逐文件 SHA256 一致。包外工作目录中的 `version`、允许本机回环的 `doctor`、目录查询和 1/1 mock plan 均通过，文本与 Mermaid 架构图 run ID 分别为 `fedaaea0e11783a6233e0c7bfbaf729c` 和 `1e4f700932488c4012c86e989e76dc08`。`hcs-tf repair` 的两轮可修复路径、第二轮重复诊断早停和三轮后上限交接均按协议完成；每个 `handoff.json` 的每轮 validation report 路径可读，报告内的 `run_id` 与轮次记录一致。Linux `.tar.gz` 仅使用 WSL2 Ubuntu 26.04 来宾自带的 `tar` 解开，与同版本 ZIP 的 417 个文件逐文件内容和权限一致，并在仅启用回环且 `PATH=/nonexistent` 的网络命名空间中通过默认入口、`version`、目录查询、`doctor`、文本与架构图生成和两套 1/1 mock plan，run ID 分别为 `a1487b0556e1d4297f3ad9074b621ff1` 和 `236a66154b04096476e19c3f99b9dc33`，同时完成三条修复状态机路径。两套官方 SHA256 清单分别由 HashiCorp 与 HCS 发布密钥完成 GPG 验签，签名证据随两个平台的包分发。

| m4l 候选归档 | SHA256 |
| --- | --- |
| Windows AMD64 ZIP | `0c08ffe332c9a5a87f0d3ae1905f1500c5144d34abb5a012b0491b41f68a00cc` |
| Linux AMD64 ZIP | `9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f` |
| Linux AMD64 tar.gz | `3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2` |

历史候选 `m4n` 的目标 Agent 和双平台离线验收记录仍可追溯。获准真实 HCS 租户的 apply/destroy 按设计进入单独的部署验收。[m4n 技术基线](../reports/m4-release-acceptance.md)

`0.1.0-m4k` 保留为修复前候选历史基线，`0.1.0-m4j` 保留为上一候选历史基线，`0.1.0-m4i` 保留为更早的修复前基线。早期 m4f Agent 验收只使用当时的包内 Skill 和工具完成 VPC＋子网路径，结果单列在发布候选报告中，不计入 m4l 的双输入验收。实测摘要见 [发布候选报告](../reports/release-candidate.md)、[Linux 运行时验收](../reports/linux-runtime-acceptance.md) 和包内 `reports/upstream-signatures.md`。

[开发计划](../docs/superpowers/plans/2026-11-30-hcs-terraform-v1.md) · [M0 兼容性实测](../m0-poc/reports/compatibility-report.md)
