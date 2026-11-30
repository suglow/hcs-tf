# Linux AMD64 运行时验收

验收日期为 2026 年 11 月 30 日，对象是发布候选 `0.1.0-m4l` 的 Linux tar.gz。

## 候选包

```text
hcs-terraform_0.1.0-m4l_linux_amd64.tar.gz
3ef7dd3d010cfc7f45f419bfc7eb77828b2c4c8b48637aedf9bf9745c29880d2
```

实际文件大小为 57194106 bytes，SHA256 与 sidecar 一致。同版本 Linux ZIP 的 SHA256 为 `9770a68e10fe7a1ea3dce93143399ffe9662838370f4796a0343795aeffa108f`，大小为 60133116 bytes。两个归档各有 417 个条目，其中 `release.json` 记录 416 个载荷文件。ZIP 与 tar.gz 的 417 个文件内容逐文件一致，文件权限逐项一致。

## 环境

| 项目 | 实测值 |
| --- | --- |
| 来宾 | WSL2，Ubuntu 26.04.1 LTS，AMD64 |
| 内核 | `6.18.58.1-microsoft-standard-WSL2` |
| 用户 | root |
| 系统 Terraform | 未安装 |
| Go | 未安装 |
| Docker | 未安装 |
| Python 3 | 已预装，但受约束运行中从 `PATH` 移除 |

验收准备使用了来宾自带的 `tar` 解包最终 tar.gz，并使用预装的 `unzip` 解包同版本 ZIP 做逐文件比较。发行包运行时没有调用 Python、Go、Docker、系统 Terraform、`unzip` 或在线 Provider Registry。

## 包与运行时检查

- 无条件默认入口返回退出码 2，并报告 `stage=usage`，不会尝试启动 Terraform 或修改包。
- `version --json` 返回 `cli_version=0.1.0-m4l`、`platform=linux_amd64`、Terraform `1.17.1` 和 Provider `2.4.29`。
- `doctor --json` 通过 Schema 阶段。
- `catalog show hcs_ecs_compute_instance --json` 返回固定 Schema、Provider 源码归档位置和两类安全组参数的冲突说明。
- 包内 CLI 和 Terraform 均保持可执行权限。Provider ZIP 中的插件条目包含可执行位。
- `manifests/provider-lock.hcl` 包含 Windows 和 Linux 两个平台校验值，SHA256 为 `05cf691893583bc1333d7a914c2efc96ad3dbc5b3e07bb47f6d5e071275c5768`。
- 包内 `bundle/licenses/third-party/` 包含 SPDX 2.3 SBOM、312 个软件包、332 条依赖关系、388 个许可证或声明文件以及 `UPSTREAM_SOURCES.md`。
- 388 条 SBOM `license-file` 引用全部解析到归档内唯一文件，并与审计来源逐字节一致。
- 包目录在隔离运行前递归移除写权限，417 个文件的内容和大小在验收前后完全一致。

## 生成与集成验证

包内 Skill 从文本需求和 Mermaid 架构图分别生成独立工程。`validate` 使用包内 Terraform 和本地 Provider 镜像完成格式检查、只读初始化、静态验证和 mock test。

| 输入 | 资源 | 引用 | run ID | 结果 |
| --- | ---: | ---: | --- | --- |
| 文本需求 | 5 | 4 | `a1487b0556e1d4297f3ad9074b621ff1` | 1/1 mock plan 通过 |
| Mermaid 架构图 | 6 | 5 | `236a66154b04096476e19c3f99b9dc33` | 1/1 mock plan 通过 |

Terraform `init` 从本地镜像安装 `huaweicloud/hcs v2.4.29`，两套 mock plan 均输出 `1 passed, 0 failed`。每份 validation report 都记录 `status=passed`、`stage=test`、CLI/Terraform/Provider 版本、平台、全部阶段输出和本次 `run_id`。

最终运行在全新的临时目录和新的 Linux 网络命名空间中启动。Linux ZIP 与 tar.gz 的逐文件检查同时包含 `zip_tar_files_identical=true`。环境检查输出为：

```text
network_interfaces=1 external_routes=0
```

运行同时设置 `PATH=/nonexistent` 和独立 `HOME`，只启用回环设备 `lo`，没有外部网络接口或路由。包内 CLI 完成 `version`、目录查询、`doctor`、生成、离线初始化、静态验证和 mock test。

## 修复状态机验收

Linux 还复用了 Windows 双输入验收生成的候选 spec，执行三条独立修复路径：

| 路径 | 各轮退出码 | 最终状态 |
| --- | --- | --- |
| 两轮可修复 | 1，0 | `status=passed` |
| 第二轮重复诊断 | 1，1 | `repeated_diagnostic_without_meaningful_change` |
| 三轮持续失败 | 1，1，1 | `round_limit_reached` |

每个 `handoff.json` 的每轮 validation report 路径均可从受限网络命名空间外读取，报告内 `run_id` 非空。两轮重复诊断路径的两个 diagnostic fingerprint 相同，均为 `a62be3b219b52758526d180b7015a4a706d49cb2077fedf7b13f96400d63b7fd`。

完整控制台记录保存在本机 `dist/m4l-final-acceptance-win/linux-runtime-acceptance.log`。WSL 来宾临时目录为 `/tmp/hcs-tf-m4l-acceptance.SXDPhQ`，验证报告位于该目录的 `results/` 下。

## 结论与边界

最终 Linux tar.gz 已在可重复的 WSL2 Ubuntu AMD64 来宾中完成目标用户路径验收，证明该路径可从包内资产运行，且不依赖系统 Terraform、Provider、Go、Docker、Python、ZIP 解包器或外部网络。

该结果不替代独立物理 Linux 主机或非 WSL 虚拟机验收。真实 HCS apply、租户权限、配额、镜像与规格可用性、项目许可证选择及第三方许可证最终法律审查仍属于发布前验收。
