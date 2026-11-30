# HCS Terraform Skill V1 候选包修复计划

> 实施时按 `superpowers:executing-plans` 逐项执行。每个复选项对应一个可单独验收的迭代。

**目标**　修复 m4i 审核中已经复现的问题，并用同一新候选包完成从 Agent 输入到可复跑工程的验收。

**基线**　源码提交 `1bacab0`，候选包 `0.1.0-m4i`。沿用 Go CLI、包内 Terraform 1.17.1、HCS Provider 2.4.29 和本地镜像。支持 Windows AMD64 与 Linux AMD64，免费交付。客户侧无需安装 Go、Python、Terraform、Provider 或 Docker，Linux tar.gz 可用系统 tar 解包。[V1 模块设计与验收要求](2026-11-30-hcs-terraform-v1.md)

## 交付约定

每个修复先写面向用户行为的回归测试，在改实现前运行并记录预期失败。实现后复跑定向用例，再设置 `HCS_TF_TEST_PACKAGE` 为绝对路径的 `m0-poc`，执行 `go test -count=1 ./...`、`go vet ./...` 和 `git diff --check`。涉及 Terraform 的行为用固定真实 CLI 与 Provider 的 mock plan 验证。每项单独提交，正文记录失败与通过结果、平台和待验证项。工具、运行目录、生成工程和压缩包按仓库约定留在 Git 之外。

重点检查五类输入和环境：混合来源的安全组 ID、在另一平台打开已有工程、合法工程遇到插件故障、从任意目录启动只读安装包、接收方只持有解压包时离线查阅许可证。

## 修复与回归

- [x] **1 · P1 · 检出错误的 ECS 安全组成员。** 在 `cmd/hcs-tf/generate_ecs_test.go` 增加混合成员用例。输入一个由本工程创建的安全组和一个租户已有安全组，仅在生成的 `main.tf` 中把后者替换为另一个合法 ID，保留原始 spec 和测试。先复现错误工程通过，再改 `internal/generate/spec.go` 和 `internal/generate/generate.go`，让断言覆盖该集合中由 `$ref`、固定 ID 和 `$var` 指定的成员。期望值从 spec 及测试变量构造。正确工程、无序集合的等价重排应通过，等长替换、增删成员应在 `stage=test` 返回 1。保留已有错连子网和安全组规则的负例。建议提交 `fix: verify all requested ECS security group IDs`。

- [x] **2 · P1 · 交付 Windows/Linux 共用的 Provider 锁文件。** 在 `internal/release/release_test.go`、`cmd/hcs-tf/generate_test.go` 和 `cmd/hcs-tf/validate_test.go` 先验证当前包与生成工程缺少 `.terraform.lock.hcl`，已有工程的锁也未被校验副本读取。由发布端用已验签的 HCS 2.4.29 两平台校验和准备同一份锁。修改 `internal/release/release.go`、工程生成入口和 `cmd/hcs-tf/preflight.go`、`validate.go`，使包和新工程携带锁，校验副本优先使用工程已有锁，无锁的旧工程可使用包内锁。验收时把同一工程带到 Windows 和 WSL，分别从本地镜像执行只读锁初始化及 mock plan，前后比对锁摘要。已有锁冲突时保留原件并报错。建议提交 `fix: ship and honor a cross-platform provider lock`。

- [x] **3 · P2 · 区分 Provider 运行故障与工程错误。** 在 `cmd/hcs-tf/validate_test.go` 增加诊断分类对照，并保留 Windows 回环受限时真实 Provider 的输出作为回归输入。修改 `cmd/hcs-tf/validate.go` 的错误分类，使插件启动、通信失败及超时返回 2，工程字段错误和断言失败返回 1。用同一合法工程在回环受限和可用条件下复核，后者应返回 0。所有失败均保留原始诊断及失败阶段。建议提交 `fix: distinguish provider runtime failures from project errors`。

- [x] **4 · P2 · 补齐可独立审阅的验证报告。** 在 `cmd/hcs-tf/validate_test.go` 先对成功、预检失败、Provider 故障和断言失败读取持久化 JSON。修改 `cmd/hcs-tf/main.go` 的报告结构和 `validate.go` 的阶段记录，保留已有字段，增加本次 `run_id`、CLI/Terraform/Provider 版本、平台及有序阶段结果。报告须显示执行到哪一步、失败原因和对应阶段输出，保留上游提供的文件位置和资源地址。两个并行工程应生成不同运行 ID 与报告路径。Agent 的修复轮数及每轮 spec 改动在交付摘要记录。建议提交 `feat: include versions and stage history in validation reports`。

- [x] **5 · P2 · 从发布包布局自动定位根目录。** 为 `doctor`、`catalog`、`generate`、`validate` 共享包定位逻辑，涉及 `cmd/hcs-tf/main.go`、`runtime.go`、`catalog.go` 和 `generate.go`。先用解压包从无关工作目录执行上述命令并省略 `--bundle`，复现错误路径。显式参数始终优先，包括显式传错时的错误；默认值根据可执行文件和受支持的包布局定位。验收覆盖路径含空格和中文、只读包目录、显式开发目录以及缺失清单，所有输出落在独立可写目录。建议提交 `fix: resolve bundle root from packaged executable`。

- [x] **6 · P2 · 修正 SBOM 中的许可证路径。** 将回归入口从源码树移到实际归档。先遍历 Windows ZIP、Linux ZIP 和 Linux tar.gz 内 SBOM 的每条 `license-file`，按包根路径读取对应文件；m4i 的两个 ZIP 各有 388 条失配。更新 `m0-poc/bundle/licenses/third-party/sbom.json` 的定位值和相应生成来源、`internal/release/release_test.go` 的断言，按包内实际布局生成 `bundle/licenses/...`。验收要求每条引用都在对应归档中唯一解析，且原文字节与获审计来源一致。建议提交 `fix: resolve SBOM license files inside release archives`。

## 新候选包验收

- [x] **7 · P1–P2 修复全部合入后，复验同一候选包。** 从干净提交使用新版本号构建，保留 m4i 作为历史基线。按实际归档和 sidecar 检查 SHA256、载荷清单、双平台锁、许可证引用和重复构建结果。更新 `internal/release/release_test.go` 中固定匹配 m4i 文案的检查，使新候选记录可按对应制品验证。Windows 宿主允许本机回环，WSL 仅开放回环并移除系统工具搜索路径，两端从最终包运行默认入口、目录查询、生成和 mock plan。

  用最终包的 `SKILL.md` 分别从文本和架构图开始，检查 VPC、子网、安全组与 ECS 的预期连接。覆盖一次可修复失败和一次持续失败，核对每轮都保留原始需求、完整复验，重复诊断或三轮上限时正确交接。保留宿主、候选版本、归档 SHA256、命令、退出码、报告和交付摘要。更新 `reports/release-candidate.md`、`reports/linux-runtime-acceptance.md` 和 README，单列早期 m4f Agent 验收。建议提交 `test: record end-to-end acceptance for the repaired candidate`。

- [x] **8 · P1 · 以 m4k 更新最终候选和双平台验收证据。** 在最终自审修复提交 `6b33a6c` 上从两个独立输出目录重建 m4k，确认三个归档逐字节一致、sidecar 匹配、每包 416 个条目和 `release.json` 的 415 个载荷，并让三个实际归档分别通过 388/388 SBOM 路径检查。Windows 使用含中文和空格的独立目录并将 416 个文件设为只读，从包外运行默认入口、版本、目录、`doctor`、文本与 Mermaid 生成和 1/1 mock plan，再验证可修复与持续失败流程。Linux 使用 WSL2 Ubuntu 26.04.1 LTS，仅使用系统 `tar` 解包，比较 ZIP 与 tar.gz 的内容和权限，在只含回环路由、`PATH=/nonexistent` 和独立 `HOME` 的网络命名空间中运行默认入口、版本、目录、`doctor`、生成和 1/1 mock plan。先修改发布候选文档契约并观察 RED，再更新 README 与两份验收报告并提交。

## 完成判定

任务 1 至 6 各自通过回归并提交，任务 7 从同一候选包通过，任务 8 使用最终源码生成 m4k 并完成双平台复验后，才签收本轮本地开发修复。任务 1、2 优先；任务 4 复用任务 3 的分类结果；任务 5、6 可独立验收。

发布签收另需全新 Windows AMD64 和独立非 WSL Linux AMD64 环境、权属方确定项目许可证，以及发行方完成第三方许可复核。若许可证变更了包内容，应以新制品摘要更新受影响的验收。获准真实 HCS 租户的权限、配额和 apply/destroy 单独记为部署验收。

## m4k 复审修复

- [x] **9 · P1 · 按 Provider Schema 生成集合断言。** 覆盖整个集合变量、`list(string)` 顺序、`set(string)` 去重和等长替换、模板样式字符串字面量，并让 `reference_count` 只统计实际资源引用。真实 Terraform 1.17.1 与 HCS Provider 2.4.29 mock plan 必须证明错误绑定返回 1，正确绑定返回 0。
- [x] **10 · P1 · 完整校验并只读使用 Provider 锁。** 包锁必须通过完整 HCL 解析，精确验证 HCS 地址、版本、约束及两平台校验值；已有工程锁必须用 `-lockfile=readonly` 初始化，损坏锁和冲突返回工程错误 1，包锁损坏返回 2。
- [ ] **11 · P2 · 使用结构化诊断区分运行时和工程失败。** Terraform test 的断言诊断即使包含 `provider plugin` 也返回 1；锁冲突及工程 schema 诊断返回 1；真实插件启动、通信和超时返回 2。
- [ ] **12 · P2 · 包定位失败仍持久化验证报告。** `validate` 先按 `--out` 建立报告目录和运行身份，再定位包；缺包、缺清单和只读包均生成含版本、平台、阶段及 `report` 路径的 JSON。
- [ ] **13 · P1 · 修复 Agent 交接验收。** 新候选的修复流程每轮从同一已确认预期独立生成并验证，不得复制遗漏 spec 生成的项目。覆盖相同诊断在第二轮、工程有实质修改但第三轮仍失败两条路径，并更新 Skill 与发布说明。
- [ ] **14 · P1 · 重建并双平台复验新候选。** 从最终修复提交生成新版本，核对归档、SHA256、Provider 锁和 SBOM；Windows 与 WSL Linux 重新完成入口、目录、doctor、生成、mock plan、可修复和持续失败流程，更新全部发布证据。
