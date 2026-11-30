# HCS Terraform 发布候选 `0.1.0-m4e`

日期为 2026 年 11 月 30 日。候选包由 `build/release.ps1` 从同一源码、固定 Terraform 1.17.1 和 HCS Provider 2.4.29 输入生成。

| 平台 | ZIP bytes | SHA256 |
| --- | ---: | --- |
| Windows AMD64 | 60267116 | `9ae8ae6768031770bb6a51ddb94e43b59376d2706946a398474e89ead91d72ec` |
| Linux AMD64 | 58870785 | `ec3bc73687d9231b9c2413b12c1920d848f347174ea068c30031b75241d197ec` |

sidecar 文件分别为：

```text
hcs-terraform_0.1.0-m4e_windows_amd64.zip.sha256
hcs-terraform_0.1.0-m4e_linux_amd64.zip.sha256
```

## 包内容

两个 ZIP 各自包含当前平台的 `hcs-tf` 和 Terraform 二进制、当前平台的 HCS Provider ZIP、固定版本 Provider 源码归档、完整 Provider Schema 目录、Skill 指令及 spec v1 参考、两个可运行示例、来源清单、运行摘要、Terraform/Provider/SDK 许可证和报告。包内 `release.json` 记录全部载荷文件摘要。

组装器的单元测试覆盖必需文件、目标平台隔离、CLI 可执行权限、清单内容和归档字节可复现性。实测脚本可从工作区以外的当前目录运行，并创建两个平台的候选包。

## 已验证

- Windows ZIP 的 sidecar SHA256 与实际文件一致。
- Windows 解压目录中的包内 CLI 报告 `cli_version=0.1.0-m4e`，其 Terraform、Provider 和平台字段与发布清单一致。
- Windows 包内 CLI 通过 `doctor`，读取固定 Provider Schema。
- 同一目录使用包内 Terraform 和本地 Provider 镜像生成并验证安全组＋ECS 示例，结果为 1/1 mock plan 通过。
- Linux CLI、Terraform 和 Provider 均为 AMD64，ZIP 中两个可执行文件保留 `0755` 权限。
- Linux 包不含 Windows 运行时，运行摘要只列出当前平台的 Terraform 和 Provider。
- 归档组装测试确认相同输入产生相同 SHA256。

## 尚待发布验收

- 在全新 Linux AMD64 主机离线解压并运行 `doctor`、`generate`、`validate`。
- 在全新 Windows AMD64 主机离线解压并重复同一流程。
- 在目标客户 Agent 中从最终 ZIP 的 `SKILL.md` 入口执行一次需求到交付的回归。
- 完成 Terraform 和 HCS Provider 发布资产的独立签名验签，并形成两套二进制的完整第三方依赖及再分发声明。当前包已包含上游直接许可证和 HCS 对应源码，正式发行合规核对尚未完成。

这些候选包用于回归和评审，不能替代生产授权、租户配额、镜像与规格可用性、网络策略或真实 apply 的验收。
