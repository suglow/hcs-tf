# M4 免费分发许可预审

审查对象为已通过技术验收的 `0.1.0-m4n` Windows ZIP、Linux ZIP 和 Linux tar.gz，以及采用 MIT 后重建的 `0.1.0-m4o` 候选。已确认交付方式为面向客户的独立免费离线包，无付费支持、收费捆绑或托管运行。客户在自己的环境中生成和 mock 验证 HCS Terraform 工程。[M4 技术验收及候选摘要](m4-release-acceptance.md)

最终候选 `0.1.0-m4p` 的第三方载荷与 `m4o` 逐字节一致。三个最终归档的摘要和许可证引用复核见验收记录。[m4p 最终候选验收](m4p-final-acceptance.md)

## 第三方组件

| 组件 | 条款与发行核对 |
|---|---|
| Terraform CLI 1.17.1 | BUSL 1.1 授予再分发和非生产使用权，并要求在副本上显著展示许可。Additional Use Grant 允许附条件的生产使用，付费且与 IBM 付费版功能显著重叠的产品可能触发竞争性提供条款，定义涵盖付费支持。按已确认的独立免费、客户本地运行模式，技术许可复核支持继续随包提供原版 Terraform。发行方的最终审查记录仍应绑定实际制品。[固定版本许可原文](https://github.com/hashicorp/terraform/blob/v1.17.1/LICENSE) · [HashiCorp 许可 FAQ](https://www.hashicorp.com/en/license-faq) |
| HCS Provider 2.4.29 | 三个归档附有 Provider 的 MPL 2.0 文本和对应的完整源码归档。MPL 2.0 第 3.2 节要求告知可执行文件的接收者如何取得对应源码。拟发布包的根目录索引直接指向随附源码，供客户离线取得，源码仍适用 MPL 2.0。[MPL 2.0 第 3 节](https://www.mozilla.org/en-US/MPL/2.0/#distribution-of-executable-form) · [Provider 2.4.29 发布页](https://github.com/huaweicloud/terraform-provider-hcs/releases/tag/v2.4.29) |
| HCS Provider 内嵌 SDK | 源码归档保留 Apache-2.0 文本及 Rackspace 版权声明，包内独立副本的正文与源码一致。发行时继续保留适用的许可、归属声明及上游 NOTICE。[Apache-2.0 第 4 节](https://www.apache.org/licenses/LICENSE-2.0#redistribution) |
| Go 和链接依赖 | `hcs-tf` 使用 Go 1.27.4，Terraform 和 HCS Provider 使用 Go 1.26.10。两版 Go 的 LICENSE 和 PATENTS 已随包提供。六个实际二进制的构建信息所列模块版本均能在 SPDX 清单中找到。Go 1.27.4 的来源链接、官方 SHA256 和许可证文本比对已补入来源记录。[Go 官方下载校验清单](https://go.dev/dl/) |

受审归档包含全部上游文本和源码，原始 `m4n` 的根目录没有许可入口，Go 1.27.4 的来源表也缺一行。发布构建现将 [第三方许可索引](../THIRD_PARTY.md) 放在三个归档根目录并纳入包清单。许可原文、源码归档和原有 NOTICE 继续随包提供。

## 项目许可证和发行状态

- 原创 CLI、Skill 文档和示例采用 **MIT**。标准正文在仓库和发行包根目录，SPDX 节点 `hcs-tf` 声明及结论均为 `MIT` 并引用根目录 `LICENSE`。未提供具体版权主体名称，版权行用 `the hcs-tf copyright holders` 指代实际权利人，年份按首发记录使用 2026。[MIT 正文](../LICENSE) · [OSI 的 MIT 许可证说明](https://opensource.org/license/mit)
- 第三方组件继续分别适用各自许可证。发行方按已确认的独立免费离线交付方式签收技术复核及最终归档摘要。若实际加入付费支持、收费捆绑或托管运行，按新模式复核 Terraform 许可。

## 新候选归档

`0.1.0-m4o` 由提交 `14713d6` 构建。以下三个归档均通过 sidecar、逐文件 SHA256、根目录许可证和 SPDX 核验。每个归档的 388 条许可证引用全部可解析，其中项目引用指向根目录 `LICENSE`。与 `m4n` 逐内容对照，Terraform 二进制、Provider 镜像、Provider 源码和 387 份第三方许可及声明的字节一致。

| 归档 | 字节数 | SHA256 |
|---|---:|---|
| Windows AMD64 ZIP | 61543594 | `7a98689803f953b962e01d9add9c3ed1bfc4e2ba6e7cad60a05ebc175a6cd176` |
| Linux AMD64 ZIP | 60175687 | `056659f9317cf9cb3bf68ff7a676abca0f591be23a60cdf0537f1b0e245f344f` |
| Linux AMD64 tar.gz | 57237397 | `96345a1870666530f14142ef2577c2e8990ad3f0db3d82d1b04f554b0f18d979` |

## m4o 离线复验

全新 Windows Sandbox AMD64 build 26100 和 WSL Linux AMD64 的仅回环网络命名空间均通过包内入口、MIT 和 SPDX 检查、`doctor`、目录查询、生成及 mock plan。两端安装目录只读，各 418 个文件的摘要在运行前后保持一致。Linux ZIP 与 tar.gz 的文件内容和权限相同。

| 平台 | 文本 mock plan | 架构图 mock plan |
|---|---|---|
| Windows Sandbox | 1/1，`cd031e7ff8467998e08c5607ea0bee0d` | 1/1，`e8c3c53c30df350b02c6f62a8581d6c9` |
| WSL Linux | 1/1，`d16aadf9450cdd029e93913452a3fdd2` | 1/1，`04655c0dbe2d79cdbb68bb96ae460e50` |

Windows Sandbox 和 WSL 均复验了错端口、错连 VPC、纠正后通过及重复错误提前交接。WSL 另复验了三轮上限、交接写入失败恢复和工作目录错误分类。全量 Go 测试和 `go vet` 通过。报告和归档证据位于 `runs/m4-license-review/`。
