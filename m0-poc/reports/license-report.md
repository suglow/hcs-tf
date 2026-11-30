# M0 许可证核对

本地 PoC 随包提供发布包中的许可证和 HCS Provider 对应版本的源码。

| 组件 | 核对结果 | 包内位置 |
| --- | --- | --- |
| Terraform 1.17.1 | 两个平台的官方 ZIP 附带相同的 Business Source License 1.1，原文含 IBM 的 Additional Use Grant | `bundle/licenses/terraform-*-LICENSE.txt` |
| HCS Provider 2.4.29 | 官方 ZIP 和源码附带 Mozilla Public License 2.0。随包提供未修改的 v2.4.29 源码归档，并保留 Provider 官方 ZIP 内的许可证 | `bundle/licenses/hcs-LICENSE`、`bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz` |
| HCS Provider 源码内置 SDK | 源码的 `huaweicloudstack/sdk/huaweicloud/LICENSE` 包含 Apache License 2.0 和 Rackspace 版权声明 | 同一源码归档、`bundle/licenses/hcs-sdk-APACHE-LICENSE.txt` |

Terraform 1.17.1 许可证允许复制、再分发及非生产使用，并要求显著展示许可证。生产使用须满足附加授权。授权将免费提供的产品归为非竞争性产品，竞争性产品的定义涵盖收费和付费支持。这个免费本地 PoC 的内置方式按上述条款进行了初步核对。若发行时加入付费支持、收费产品捆绑或托管交付，应结合实际产品重新核对授权。 [Terraform 1.17.1 许可证原文](https://github.com/hashicorp/terraform/blob/v1.17.1/LICENSE) · [HashiCorp 许可证 FAQ](https://www.hashicorp.com/en/license-faq)

HCS Provider 的公开发行包需继续附带 MPL 文本、保留上游声明，并告知接收方如何取得对应源码。可直接使用包内源码归档，也可从华为 v2.4.29 Release 获取。 [华为 v2.4.29 Release](https://github.com/huaweicloud/terraform-provider-hcs/releases/tag/v2.4.29) · [MPL 2.0 第 3 节](https://www.mozilla.org/en-US/MPL/2.0/#distribution-of-executable-form) · [Apache 2.0 第 4 节](https://www.apache.org/licenses/LICENSE-2.0)

Terraform 和 HCS Provider 的官方 SHA256 清单、公钥与分离签名已核对，详情见 [上游发布签名核对](upstream-signatures.md)。

## 传递依赖与机器可读清单

第三方证据位于 `bundle/licenses/third-party/`。`sbom.json` 是 SPDX 2.3 文档，`THIRD_PARTY_NOTICES.md` 提供逐组件的人读清单，`components/` 保存审计时实际读取的许可证、NOTICE 和专利授权原文。`UPSTREAM_SOURCES.md` 记录 Go 1.26.10 官方源码的位置和 SHA256。

| 二进制 | 平台 | 二进制构建信息中的模块数 |
| --- | --- | ---: |
| Terraform 1.17.1 | Linux AMD64 | 258 |
| Terraform 1.17.1 | Windows AMD64 | 258 |
| HCS Provider 2.4.29 | Linux AMD64 | 59 |
| HCS Provider 2.4.29 | Windows AMD64 | 58 |
| hcs-tf | 两端 | 7 |

两个平台合并去重后，SPDX 文档包含 312 个软件包和 332 条依赖关系，保留 388 个许可证或声明文件。检测到的许可证表达式覆盖 Apache-2.0、BSD-2-Clause、BSD-3-Clause、BUSL-1.1、ISC、MIT 和 MPL-2.0。Terraform Windows 包额外链接的 `github.com/Microsoft/go-winio` 与 Linux 包额外链接的 `github.com/prometheus/procfs` 均已单独记录；Provider 的 Linux 链接模块也包含 `golang.org/x/sys v0.13.0`。

清单由三个二进制入口生成：对固定二进制运行 `go version -m` 读取实际构建模块，运行 `go list -deps` 将链接包映射到模块，再用 `go-licenses csv` 分别审计 Linux 和 Windows 构建图。Go 1.26.10 源码归档从 go.dev 官方下载清单取得，下载后核对了 SHA256 `fd63e883ba2f2bfca93c1646b31ebef63e2b1e4d2b317c9789d976a68d81f36f`。

`hcs-tf` 原始源码的项目许可证仍标记为 `NOASSERTION`。对外发布前必须由产品权属方选择并加入项目许可证。对 312 个依赖包的自动分类和原文打包并不替代发行方对 BUSL 生产使用条件、MPL 源码可得性以及其他声明义务的最终法律审核。
