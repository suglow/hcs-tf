# HCS Terraform 发布候选 `0.1.0-m4h`

日期为 2026 年 11 月 30 日。候选包由 `build/release.ps1` 从同一源码、固定 Terraform 1.17.1 和 HCS Provider 2.4.29 输入生成。

| 平台与格式 | bytes | SHA256 |
| --- | ---: | --- |
| Windows AMD64 ZIP | 60271673 | `78e9b5f5a96ddf5302a797f67ade742e143e783f03ba6fe95437203bb0209344` |
| Linux AMD64 ZIP | 58888779 | `83973e7ea2239ce7eed35a26786663db8fa36f52ca3512baf3137253e6a0c97d` |
| Linux AMD64 tar.gz | 56902976 | `5c53b7301e04e4c15e26fd42ae1067e3f9be0201b2222da2aa78ceebdf5ec089` |

sidecar 文件分别为：

```text
hcs-terraform_0.1.0-m4h_windows_amd64.zip.sha256
hcs-terraform_0.1.0-m4h_linux_amd64.zip.sha256
hcs-terraform_0.1.0-m4h_linux_amd64.tar.gz.sha256
```

## 包内容

Windows ZIP、Linux ZIP 和 Linux tar.gz 均包含当前平台的 `hcs-tf` 和 Terraform 二进制、当前平台的 HCS Provider ZIP、固定版本 Provider 源码归档、完整 Provider Schema 目录、Skill 指令及 spec v1 参考、两个可运行示例、来源清单、运行摘要、Terraform/Provider/SDK 许可证和报告。`manifests/upstream/` 携带 Terraform 与 Provider 官方 SHA256 清单、分离签名、公钥和签名核对报告。包内 `release.json` 记录全部载荷文件摘要。

组装器的单元测试覆盖必需文件、目标平台隔离、CLI 可执行权限、CLI 目标平台与 AMD64 格式校验、清单内容和归档字节可复现性。实测脚本可从工作区以外的当前目录运行，并创建两个平台的候选包。

## 已验证

- 三个最终归档的 sidecar SHA256 均与实际文件一致。
- Windows 解压目录中的包内 CLI 报告 `cli_version=0.1.0-m4h`，其 Terraform、Provider 和平台字段与发布清单一致。
- Windows 包内 CLI 通过 `doctor`，读取固定 Provider Schema。
- 同一目录使用包内 Terraform 和本地 Provider 镜像生成并验证安全组＋ECS 示例，结果为 1/1 mock plan 通过。
- Linux CLI、Terraform 和 Provider 均为 AMD64，ZIP 与 tar.gz 中两个可执行文件均保留 `0755` 权限。
- Linux 包不含 Windows 运行时，运行摘要只列出当前平台的 Terraform 和 Provider。
- 最终 Linux tar.gz 仅使用 WSL2 Ubuntu 26.04 自带的 `tar` 解开，解包后与同版本 ZIP 的 24 个条目逐文件一致，运行摘要中的 Terraform 和 Provider 镜像哈希均通过校验。
- 最终 Linux tar.gz 已在 WSL2 Ubuntu 26.04 AMD64 来宾中通过 `version`、`doctor`、安全组＋ECS 生成和 mock validation。生成结果为 7 个资源、5 个引用，验证结果为 1/1 通过。
- Linux 来宾最初未安装 Terraform、Go 或 Docker。全新临时工程在仅启用 `lo` 且没有外部路由的网络命名空间中完成本地 Provider 初始化和验证。再次设置 `PATH=/nonexistent` 后仍以相同结果通过，未依赖系统 Python、Go、Docker、Terraform 或在线下载。
- Terraform 1.17.1 的官方 SHA256 清单由 HashiCorp 公钥签名子密钥 `374EC75B485913604A831CC7C820C6D5CD27AB87` 验签，GPG 返回 `GOODSIG` 与 `VALIDSIG`。
- HCS Provider 2.4.29 的官方 SHA256 清单由 Terraform Registry 公布的发布密钥 `F525CEF54637C06794CC5C674FFE1736199213B8` 验签，GPG 返回 `GOODSIG` 与 `VALIDSIG`。
- 四个官方 Terraform/Provider AMD64 归档均匹配签名后的 SHA256 清单。包内 Terraform 与官方 ZIP 的对应条目逐字节一致，包内 Provider ZIP 与签名清单直接一致。
- 两次验签使用最终 ZIP 内附公钥和签名再次复跑。隔离密钥环没有本地 Web of Trust，GPG 因此显示 `TRUST_UNDEFINED`，信任锚为官方 HTTPS 公钥来源和 Terraform Registry 固定版本元数据。
- 归档组装测试确认相同输入产生相同 ZIP 和 tar.gz SHA256。两次独立 Linux tar.gz 构建均得到 `5c53b7301e04e4c15e26fd42ae1067e3f9be0201b2222da2aa78ceebdf5ec089`。
- 完整 Go 回归通过，覆盖额外安全组成员必须失败、合法 set 嵌套块可验证、map 内引用可检测错误关联，以及 Skill 参考示例生成 VPC→子网→ECS 工程后通过 1/1 mock plan。
- 无历史上下文的目标 Agent 仅按最终 Windows ZIP 的 `SKILL.md` 和包内工具完成 `version`、`doctor`、目录查询、VPC＋子网生成与 mock 验证。生成结果为 2 个资源、1 个引用，运行结果为 1/1 通过，且未修改包或跟踪工作区。禁用本机回环时 `doctor` 正确返回 2，允许回环后通过。

## 尚待发布验收

- 在全新 Windows AMD64 主机离线解压并重复同一流程。
- 在独立物理 Linux AMD64 主机或非 WSL 虚拟机中重复离线验收。本次 WSL2 Ubuntu AMD64 验收见 [Linux 运行时验收](linux-runtime-acceptance.md)。
- 形成两套二进制的完整第三方传递依赖及再分发声明。当前包已包含上游直接许可证、HCS 对应源码和上游发布签名证据，正式发行合规核对尚未完成。
- 使用获准的真实 HCS 租户完成权限、配额、镜像、规格、网络策略及 apply/destroy 验收。

这些候选包用于回归和评审，不能替代生产授权、租户配额、镜像与规格可用性、网络策略或真实 apply 的验收。
