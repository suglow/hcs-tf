# M0 许可证核对

本地 PoC 随包提供发布包中的许可证和 HCS Provider 对应版本的源码。

| 组件 | 核对结果 | 包内位置 |
| --- | --- | --- |
| Terraform 1.17.1 | 两个平台的官方 ZIP 附带相同的 Business Source License 1.1，原文含 IBM 的 Additional Use Grant | `bundle/licenses/terraform-*-LICENSE.txt` |
| HCS Provider 2.4.29 | 官方 ZIP 和源码附带 Mozilla Public License 2.0。随包提供未修改的 v2.4.29 源码归档，并保留 Provider 官方 ZIP 内的许可证 | `bundle/licenses/hcs-LICENSE`、`bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz` |
| HCS Provider 源码内置 SDK | 源码的 `huaweicloudstack/sdk/huaweicloud/LICENSE` 包含 Apache License 2.0 和 Rackspace 版权声明 | 同一源码归档、`bundle/licenses/hcs-sdk-APACHE-LICENSE.txt` |

Terraform 1.17.1 许可证允许复制、再分发及非生产使用，并要求显著展示许可证。生产使用须满足附加授权。授权将免费提供的产品归为非竞争性产品，竞争性产品的定义涵盖收费和付费支持。这个免费本地 PoC 的内置方式按上述条款进行了初步核对。若发行时加入付费支持、收费产品捆绑或托管交付，应结合实际产品重新核对授权。 [Terraform 1.17.1 许可证原文](https://github.com/hashicorp/terraform/blob/v1.17.1/LICENSE) · [HashiCorp 许可证 FAQ](https://www.hashicorp.com/en/license-faq)

HCS Provider 的公开发行包需继续附带 MPL 文本、保留上游声明，并告知接收方如何取得对应源码。可直接使用包内源码归档，也可从华为 v2.4.29 Release 获取。 [华为 v2.4.29 Release](https://github.com/huaweicloud/terraform-provider-hcs/releases/tag/v2.4.29) · [MPL 2.0 第 3 节](https://www.mozilla.org/en-US/MPL/2.0/#distribution-of-executable-form) · [Apache 2.0 第 4 节](https://www.apache.org/licenses/LICENSE-2.0)

Terraform 和 HCS Provider 的官方 SHA256 清单、公钥与分离签名已核对，详情见 [上游发布签名核对](upstream-signatures.md)。正式对外发行前仍需盘点两套二进制的第三方传递依赖及其再分发声明，形成完整清单。此次核对覆盖了随包附带的上游许可证、HCS 对应源码和发布签名证据。
