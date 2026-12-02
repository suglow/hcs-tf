# 构建、分发与验收

## 开发资产与发行入口

固定资产清单记录 Terraform、HCS Provider 和 Provider 源码的版本与来源。开发机可还原 `m0-poc/` 的包结构，用固定工具运行源码集成测试。Windows 开发机运行 `build/release.ps1` 交叉编译两个 AMD64 CLI，再运行 `hcs-release` 核对输入并生成归档。构建也刷新 Git 管理的 `skill/`。客户复制完整的 `skill/` 就能安装。仓库里的 Terraform 用 ZIP 保存，`hcs-tf` 在运行时解压到临时目录并按固定摘要核验。[开发机准备与命令](development.md) · [资产清单](../m0-poc/manifests/sources.json) · [发行脚本](../build/release.ps1)

在 Windows 开发机的仓库根目录构建候选时，可用独立输出目录保存结果。

```powershell
./build/release.ps1 -Version 0.1.0-local -OutputDirectory ./dist/releases-local
```

如需复核已验收候选的归档摘要，应使用验收报告所列归档。候选版本号、构建输入和二进制内容共同决定归档字节。

## 归档布局

| 路径 | 用途 |
| --- | --- |
| `SKILL.md`、`references/`、`examples/` | Agent 指令、输入与修复协议、spec 样例 |
| `bin/<platform>/` | 目标平台的 `hcs-tf` |
| `bundle/bin/<platform>/`、`bundle/provider-mirror/` | 固定 Terraform 和该平台 HCS Provider ZIP |
| `bundle/catalog/`、`bundle/provider-source/` | 离线资源 Schema 和 Provider 2.4.29 源码归档 |
| `manifests/`、`reports/` | 固定版本、运行时摘要、Provider 锁、上游签名输入和随包报告 |
| `LICENSE`、`THIRD_PARTY.md`、`bundle/licenses/` | 项目 MIT 正文、第三方许可入口、许可原文及 SPDX 清单 |
| `release.json`、归档旁的 `.sha256` | 包内逐文件摘要和归档本体摘要 |

Windows 发行 ZIP，Linux 发行 ZIP 和 tar.gz。归档按排序后的文件路径、固定归档时间戳和平台需要的文件权限写入。使用同一组二进制及其他相同输入可重复打出相同归档。[打包实现](../internal/release/release.go)

## 验收证据

| 层次 | 核对内容 |
| --- | --- |
| 源码回归 | Go 单元测试与真实 Terraform、Provider 集成测试。设置 `HCS_TF_TEST_PACKAGE` 后可跑包内工具用例。 |
| 发行完整性 | 目标二进制架构、归档 SHA256、逐文件清单、上游签名与对应二进制、许可证引用和重封包字节一致性。Provider 源码按固定来源摘要核对。 |
| 目标 Agent | 从原始需求文本和 Mermaid 架构图独立生成 spec，验证并记录修复与交接。 |
| 干净环境 | Windows Sandbox 和独立 Alpine Linux 来宾使用最终归档及相同的确认 spec，离线执行自检、目录查询、生成、mock plan 与修复回归。WSL 提供附加回归。 |

已验收候选的指纹、平台环境、用例结果和运行 ID 见 [M4 最终候选验收](../reports/m4p-final-acceptance.md)。[机器可读索引](../reports/m4-release-acceptance.json) 将当前候选的三个归档和两平台原始报告关联起来。运行 `TestCurrentCandidateAcceptanceEvidence` 时，设置 `HCS_TF_TEST_CURRENT_CANDIDATE_DIR` 和 `HCS_TF_TEST_ACCEPTANCE_RUNS` 可同时核对归档与原始证据。[索引检查实现](../internal/release/acceptance_test.go)

## 分发状态

原创 CLI、Skill 文档和示例采用 MIT，已确认的交付方式为独立免费离线包。Terraform、Provider 和其他组件各自保留其许可及归属声明。对外分发仍待发行方签收本版本的第三方再分发复核结论。[项目许可证](../LICENSE) · [第三方许可索引](../THIRD_PARTY.md) · [分发许可复核](../reports/m4-distribution-license-review.md)
