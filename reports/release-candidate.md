# HCS Terraform 发布候选 `0.1.0-m4f`

日期为 2026 年 11 月 30 日。候选包由 `build/release.ps1` 从同一源码、固定 Terraform 1.17.1 和 HCS Provider 2.4.29 输入生成。

| 平台 | ZIP bytes | SHA256 |
| --- | ---: | --- |
| Windows AMD64 | 60257034 | `424e1ba4227d6843407e9fe3e4b68b78e1434cee95184caceb3df20a6a1964b5` |
| Linux AMD64 | 58874149 | `9aae8724969ceee5188c8d3efd26565d2d868a467c67845cfa21b1827a48acef` |

sidecar 文件分别为：

```text
hcs-terraform_0.1.0-m4f_windows_amd64.zip.sha256
hcs-terraform_0.1.0-m4f_linux_amd64.zip.sha256
```

## 包内容

两个 ZIP 各自包含当前平台的 `hcs-tf` 和 Terraform 二进制、当前平台的 HCS Provider ZIP、固定版本 Provider 源码归档、完整 Provider Schema 目录、Skill 指令及 spec v1 参考、两个可运行示例、来源清单、运行摘要、Terraform/Provider/SDK 许可证和报告。包内 `release.json` 记录全部载荷文件摘要。

组装器的单元测试覆盖必需文件、目标平台隔离、CLI 可执行权限、CLI 目标平台与 AMD64 格式校验、清单内容和归档字节可复现性。实测脚本可从工作区以外的当前目录运行，并创建两个平台的候选包。

## 已验证

- Windows ZIP 的 sidecar SHA256 与实际文件一致。
- Windows 解压目录中的包内 CLI 报告 `cli_version=0.1.0-m4f`，其 Terraform、Provider 和平台字段与发布清单一致。
- Windows 包内 CLI 通过 `doctor`，读取固定 Provider Schema。
- 同一目录使用包内 Terraform 和本地 Provider 镜像生成并验证安全组＋ECS 示例，结果为 1/1 mock plan 通过。
- Linux CLI、Terraform 和 Provider 均为 AMD64，ZIP 中两个可执行文件保留 `0755` 权限。
- Linux 包不含 Windows 运行时，运行摘要只列出当前平台的 Terraform 和 Provider。
- 最终 Linux ZIP 的 sidecar SHA256 与实际文件一致。原生 Linux 解包后，运行摘要中的 Terraform 和 Provider 镜像哈希均通过校验。
- 最终 Linux ZIP 已在 WSL2 Ubuntu 26.04 AMD64 来宾中通过 `version`、`doctor`、catalog、安全组＋ECS 生成和 mock validation。生成结果为 7 个资源、5 个引用，验证结果为 1/1 通过。
- Linux 来宾最初未安装 Terraform、Go 或 Docker。全新临时工程在仅启用 `lo` 且没有外部路由的网络命名空间中完成本地 Provider 初始化和验证。再次设置 `PATH=/nonexistent` 后仍以相同结果通过，未依赖系统 Python、Go、Docker、Terraform 或在线下载。
- 归档组装测试确认相同输入产生相同 SHA256。
- 完整 Go 回归通过，覆盖额外安全组成员必须失败、合法 set 嵌套块可验证、map 内引用可检测错误关联，以及 Skill 参考示例生成 VPC→子网→ECS 工程后通过 1/1 mock plan。
- 无历史上下文的目标 Agent 仅按最终 Windows ZIP 的 `SKILL.md` 和包内工具完成 `version`、`doctor`、目录查询、VPC＋子网生成与 mock 验证。生成结果为 2 个资源、1 个引用，运行结果为 1/1 通过，且未修改包或跟踪工作区。禁用本机回环时 `doctor` 正确返回 2，允许回环后通过。

## 尚待发布验收

- 在全新 Windows AMD64 主机离线解压并重复同一流程。
- 在独立物理 Linux AMD64 主机或非 WSL 虚拟机中重复离线验收。本次 WSL2 Ubuntu AMD64 验收见 [Linux 运行时验收](linux-runtime-acceptance.md)。
- 完成 Terraform 和 HCS Provider 发布资产的独立签名验签，并形成两套二进制的完整第三方依赖及再分发声明。当前包已包含上游直接许可证和 HCS 对应源码，正式发行合规核对尚未完成。

这些候选包用于回归和评审，不能替代生产授权、租户配额、镜像与规格可用性、网络策略或真实 apply 的验收。
