# HCS Terraform M0 PoC

这个包在 Linux 和 Windows AMD64 上用内置 Terraform 1.17.1、HCS Provider 2.4.29 和本地 Provider 镜像验证 VPC 与子网。运行所需的系统工具为 Linux 的 POSIX shell 和基础命令，或 Windows PowerShell。验证使用固定的 `mock_provider` 用例，执行范围为 plan。

解包后，在包根目录运行当前平台的命令。

```sh
sh scripts/run-linux.sh
```

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\run-windows.ps1
```

每次运行会在 `reports/` 写入平台 JSON 报告和命令输出。Windows 上的 Terraform 插件通信需要允许本机回环 TCP。

- [兼容性报告](reports/compatibility-report.md)
- [许可证核对](reports/license-report.md)
- [上游发布签名核对](reports/upstream-signatures.md)
- [官方下载地址和 SHA256](manifests/sources.json)
- [实际导出的 Provider Schema](bundle/catalog/providers-schema.json)

HCS Provider 的 MPL 2.0 许可证见 `bundle/licenses/hcs-LICENSE`，对应源码见 `bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz`。Terraform 的 Business Source License 1.1 见 `bundle/licenses/terraform-*-LICENSE.txt`。
