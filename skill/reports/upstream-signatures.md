# 上游发布签名核对

核对日期为 2026 年 11 月 30 日。范围为 Terraform 1.17.1 和 HCS Provider 2.4.29 的官方 SHA256 清单、公钥、签名以及候选包使用的归档。

## 签名结果

| 发布物 | 主密钥指纹 | 实际签名密钥 | 签名时间（UTC） | GPG 结果 |
| --- | --- | --- | --- | --- |
| Terraform 1.17.1 | `C874011F0AB405110D02105534365D9472D7468F` | `374EC75B485913604A831CC7C820C6D5CD27AB87` | 2026-10-28T17:06:46Z | `GOODSIG`、`VALIDSIG` |
| HCS Provider 2.4.29 | `F525CEF54637C06794CC5C674FFE1736199213B8` | 同主密钥 | 2026-11-09T03:32:22Z | `GOODSIG`、`VALIDSIG` |

HashiCorp 公钥来自 `https://www.hashicorp.com/.well-known/pgp-key.txt`。Keybase 的 `https://keybase.io/hashicorp/pgp_keys.asc` 返回字节相同的副本。Terraform Registry 2.4.29 Linux AMD64 下载元数据列出了 HCS 公钥、签名地址和归档 SHA256，其中公钥 ID 为 `4FFE1736199213B8`，与签名包一致。

验签使用隔离的 GnuPG 主目录，没有导入用户个人密钥环。GPG 对两份签名均报告 `TRUST_UNDEFINED`，因为公钥没有本地 Web of Trust 认证。信任锚来自上述官方 HTTPS 公钥来源和 Terraform Registry 的固定版本元数据。

## 证据文件

| 文件 | SHA256 |
| --- | --- |
| `terraform_1.17.1_SHA256SUMS` | `409e0070c49c6d754d2cd52883ce7cef03fc3f190d13c97150035b9a181027cb` |
| `terraform_1.17.1_SHA256SUMS.sig` | `78279dbdc5a948fde11156fc0c93495c577818ae7b699e2225df2fff1a026965` |
| `terraform-provider-hcs_2.4.29_SHA256SUMS` | `e62536e45ab2123be481f070233afe07e5f175061f49f982e561ac7106cd9ae6` |
| `terraform-provider-hcs_2.4.29_SHA256SUMS.sig` | `11f9549cb028c3d43fc8fb0d13a87e721ce60a169f9e78e98c2dceb0757cf005` |
| `hashicorp-public-key.asc` | `c2f5bc1163bd8d15a711616b587bcede212d045a5b8b52df01c74095897cd065` |
| `huaweicloud-public-key.asc` | `2c65679ecf77299d80b3c7b5908362e22bfa9b887f1def9b8d8339c924e750ea` |

## 归档与候选包一致性

签名后的校验和清单与重新下载的官方归档一致。

| 归档 | SHA256 | 结果 |
| --- | --- | --- |
| `terraform_1.17.1_linux_amd64.zip` | `4638628058e71a55212b1c563712eac03b902128f40740f3dc8174df12135061` | 匹配签名清单 |
| `terraform_1.17.1_windows_amd64.zip` | `a3b71365cff94c0f978cf75d86addb075ea1bb6409055ea0ab359bf057d7898a` | 匹配签名清单 |
| `terraform-provider-hcs_2.4.29_linux_amd64.zip` | `f0726de108a9e522a12718ed3f2d1dbbab7c8ef6dae168ab27018d7f22d8e4d4` | 匹配签名清单 |
| `terraform-provider-hcs_2.4.29_windows_amd64.zip` | `7b76c33e4489b43f841a4b75611b6d8481bd9542fa65658af3294ebbce18d71b` | 匹配签名清单 |
| `v2.4.29.tar.gz` | `78559d88e5bfa8b4dcfd26aaa5204118cdb154d290bc2beeb10f896ad29ffa38` | 匹配来源清单 |

候选包中的 Terraform Linux 二进制 SHA256 为 `1eaecd79a92a0114d70017b5d5e274c12e5b4561d971ff0b5e24073cddd287dc`，Windows 二进制为 `c152bb0160650828f9b8ec0f43b85ecbcc4af0ee9f1f01ea69271be769a06901`。两者分别与官方 ZIP 中的 `terraform` 和 `terraform.exe` 条目一致。

候选包中的两平台 Provider ZIP 和固定 Provider 源码归档也与上表字节一致。Provider 源码归档不在 Provider 签名的 SHA256 清单内，其来源为对应 GitHub `v2.4.29` 标签归档，并由本地来源清单固定字节摘要。
