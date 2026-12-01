# Terraform 0.12 部署脚本兼容性验证

`0.1.0-m4q` 从干净提交 `ca1a47c` 构建。HCS Provider 2.4.29 的上游 README 将 Terraform 0.12.x 列为要求。此前的生成脚本将离线工具版本 1.17.1 写成部署约束，Terraform 0.12 无法运行该配置。[HCS Provider 2.4.29](https://github.com/huaweicloud/terraform-provider-hcs/blob/v2.4.29/README.md)

## 兼容方式

- `main.tf` 使用 `required_version = "~> 0.12.31"` 和 `hcs = "= 2.4.29"`。本次实测补丁版本为 0.12.31。
- `hcs-tf validate` 在临时副本中把这两项声明转换为内置 Terraform 1.17.1 和命名空间 Provider 声明，再执行原有离线流程。资源、变量和引用使用源文件内容。项目的 mock 测试和锁文件用于验证流程。
- 测试用的 Terraform 0.12.31 来自 HashiCorp 官方发布，下载归档的 SHA256 与官方清单一致。0.12.31 读取从 Skill 包解出的 HCS Provider 2.4.29 本地插件。Skill 包随附的 Terraform 仍为 1.17.1。[Terraform 0.12.31 发布](https://releases.hashicorp.com/terraform/0.12.31/)

## 双平台验证

Windows AMD64 主机和仅启用本机回环的 WSL Linux AMD64 使用新候选归档复现了教程。三个案例和修复后的工程均在 Terraform 0.12.31 通过本地插件初始化和 `validate -json`。运行前后部署 `main.tf` 摘要相同。内置 Terraform 1.17.1 的 mock 结果如下。

| 场景 | Windows run ID | Linux run ID |
| --- | --- | --- |
| 新建 VPC 与子网，1/1 | `a37f3983ed7846d873a29f8aa83156f2` | `154c6642c023aef0bad1da739854af15` |
| 架构图中的 ECS 与安全组，1/1 | `a2723460577976e9ddf04fdbbe3ca5dd` | `693f542012c62c769b1f28582183c3dd` |
| 通过变量引用既有 VPC，1/1 | `89d55248fd01caded050541f2e62cfc8` | `d8c22b96efe82ccf915f21194b25f265` |
| 错绑 VPC 的第一轮，断言失败 | `3ec9d1da25668f004eac00308c89051a` | `c4aafbce494d4075abe35f719e007792` |
| 修复第二轮，1/1 | `c72885d9c7347eb4cf134eb4014ee17d` | `08cd80a30d11c6b74ec103b2a87830ea` |

## 候选归档

| 归档 | SHA256 |
| --- | --- |
| Windows AMD64 ZIP | `e0d06a200646e15e3eff12db29ade9fd930e32b35924bc45aa861df441821c6c` |
| Linux AMD64 ZIP | `d288f838e543369b1efbcb8eb26a58d2ae9697fcc2ac2e30f33d63e0e66beb48` |
| Linux AMD64 tar.gz | `ededff4fd275d747862ae9de36142c72cc73cfcd5473d24413b19b4634dd391a` |

本次验证覆盖部署配置的初始化、静态兼容性与离线 mock。真实 HCS 租户的 plan、apply 以及全套 M4 环境复验仍属于独立验收。[案例教程](../docs/tutorial.md) · [m4p 的 M4 基线](m4p-final-acceptance.md)
