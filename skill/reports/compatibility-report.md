# HCS Terraform M0 兼容性实测

测试日期为 2026 年 11 月 30 日。Terraform 和 Provider 分别固定在 1.17.1 和 2.4.29，两端均采用 AMD64 官方二进制。

| 检查 | Linux AMD64 | Windows AMD64 |
| --- | --- | --- |
| 环境 | 全新 Alpine 3.22.8 来宾，仅有本机回环接口 | 当前 Windows 主机，原生 PowerShell 5.1，独立测试目录和 Terraform CLI 配置 |
| 完整性与安装 | SHA256 通过，本地镜像 `init -backend=false -input=false` 通过 | SHA256 通过，同一镜像初始化通过 |
| Schema | 198 个资源、80 个数据源 | 与 Linux 导出的 Schema 字节完全相同 |
| VPC | `fmt`、`validate` 及 1 条 mock plan 通过 | 同样通过 |
| VPC + 子网 | `fmt`、`validate` 及 1 条 mock plan 通过 | 同样通过 |

两个平台的 `validate` 均为 0 条错误、0 条警告。VPC 用例断言名称、CIDR 和指定的 mock ID，子网用例断言 CIDR、网关和对同一 mock VPC ID 的引用。测试只使用本地模拟值，无需 HCS 账号或 AK/SK。 [Terraform Mock Provider 文档](https://developer.hashicorp.com/terraform/language/tests/mocking)

Linux 来宾启动时确认 PATH 中没有 Python、Go、Terraform、HCS Provider 和 Docker。QEMU 使用 `-nic none`，来宾仅看到 `lo`。Windows 第一次在受限沙箱里运行时，Terraform 已安装 Provider，但沙箱拒绝了到 `127.0.0.1` 的插件连接，导致 Schema RPC 失败。同一脚本在允许本机回环的原生 Windows 上通过。全新 Windows 虚拟机验收仍待执行。

包内 Provider ZIP 与两份官方 Terraform ZIP 的 SHA256 均与上游发布清单一致。CLI 安装方法仅配置文件系统镜像，关闭版本检查。Terraform 提示从该镜像计算的锁文件只覆盖本次运行的平台，因此两个平台都独立初始化和生成锁文件。两份 SHA256 清单已分别通过 HashiCorp 和 HCS 发布公钥完成 GPG 验签，详见 [上游发布签名核对](upstream-signatures.md)。 [Terraform 1.17.1 发布页](https://releases.hashicorp.com/terraform/1.17.1/) · [HCS Provider 2.4.29 发布资产](https://github.com/huaweicloud/terraform-provider-hcs/releases/expanded_assets/v2.4.29)

- [Linux 测试报告](linux-test-report.json) · [Linux 来宾日志](linux-guest-console.log)
- [Windows 测试报告](windows-test-report.json)
- [许可证核对](license-report.md)
