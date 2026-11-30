# Linux AMD64 运行时验收

验收日期为 2026 年 11 月 30 日。对象为发布候选 `0.1.0-m4i` 的 Linux tar.gz。

## 候选包

```text
hcs-terraform_0.1.0-m4i_linux_amd64.tar.gz
feb08cd5156b78ade8943fd759260288079b9db6ce02a28c03b77e84dbcbcda5
```

实际文件大小为 57078137 bytes，SHA256 与 sidecar 一致。tar.gz 共 415 个条目，其中 `release.json` 记录 414 个载荷文件。仅使用 WSL 来宾自带的 `tar` 解包，不要求系统 `unzip`。包内 CLI 和 Terraform 权限均为 `0755`，Provider 归档中的插件条目包含可执行位。同版本 Linux ZIP 也由单独构建生成，两个归档的 415 个条目逐文件一致。

## 环境

| 项目 | 实测值 |
| --- | --- |
| 来宾 | WSL2，Ubuntu 26.04.1 LTS，AMD64 |
| 内核 | `6.18.54.1-microsoft-standard-WSL2` |
| 用户 | root |
| 系统 Terraform | 未安装 |
| Go | 未安装 |
| Docker | 未安装 |
| Python 3 | 已预装，但强约束运行中从 `PATH` 移除 |

验收环境最初没有 `unzip`。为把 ZIP 写入 WSL 原生文件系统并保留 Unix 权限，测试机安装了 `unzip`。发行包运行时没有调用该系统工具。

## 包与运行时检查

- `version --json` 返回 `cli_version=0.1.0-m4i`、`platform=linux_amd64`、Terraform `1.17.1` 和 Provider `2.4.29`。
- `doctor --bundle <root> --json` 通过 Schema 阶段。
- 包内 `manifests/upstream/` 包含两套官方 SHA256 清单、分离签名、公钥和验签报告，文件权限均为 `0644`。
- 包内 `bundle/licenses/third-party/` 包含 SPDX 2.3 SBOM、312 个软件包、332 条依赖关系、388 个许可证或声明文件，以及 `UPSTREAM_SOURCES.md`。
- 包内 Terraform 是静态链接的 AMD64 ELF。
- `manifests/runtime.sha256` 中的 Terraform 与 Provider 镜像两项在实际解包目录中均通过校验。
- `catalog list` 返回 198 个资源和 80 个数据源，`catalog show hcs_vpc_subnet` 返回固定 Schema 和源码引用。

## 生成与集成验证

首次端到端运行使用包内安全组＋ECS 示例。`generate` 返回 7 个资源、5 个引用和 3 个变量。`validate` 使用包内 Terraform 和本地 Provider 镜像，完成格式检查、初始化、静态验证和 mock test。

```text
expected=1
passed=1
status=passed
stage=test
```

Terraform `init` 从本地镜像安装 `huaweicloud/hcs v2.4.29`，mock plan 输出为 `1 passed, 0 failed`。

为排除已有 `.terraform` 目录、在线下载和宿主机工具的影响，最终运行在全新临时目录和新的 Linux 网络命名空间中启动。环境检查输出为：

```text
network_interfaces=1 external_routes=0
```

运行同时设置 `PATH=/nonexistent` 和独立 `HOME`，只启用回环设备 `lo`，没有任何外部网络接口或路由。包内 CLI 仍完成 `version`、目录查询、`doctor`、生成、离线初始化、静态验证和 mock test，结果保持 7 个资源、5 个引用、3 个变量和 `1/1 passed`。

## 结论与边界

最终 Linux tar.gz 已在干净度可重复的 WSL2 Ubuntu AMD64 来宾中完成目标用户路径验收，并证明该路径可从包内资产运行且不依赖系统 Terraform、Provider、Go、Docker、Python、ZIP 解包器或外部网络。

该结果不替代独立物理 Linux 主机或非 WSL 虚拟机验收。真实 HCS `apply`、租户权限、配额、镜像与规格可用性、项目许可证选择及第三方许可证最终法律审查仍属于发布前验收。
