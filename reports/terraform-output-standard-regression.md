# Terraform 输出规范双平台回归

回归基线为提交 `a6dec66`。预编译 Skill 使用 `hcs-tf 0.1.0-m4s`、Terraform 1.17.1 和 HCS Provider 2.4.29 做离线 mock。模块化部署示例另用 Terraform 0.12.31 与同版 Provider 做静态检查。[Terraform 输出规范](../skill/references/terraform-output-standard.md)

## 原有功能

Windows AMD64 原生执行 Go 全量测试，Linux AMD64 测试程序在 WSL Ubuntu 26.04.1 中以普通账号运行。Linux 集成测试仅启用本机回环，无外部路由。

覆盖包自检和完整性、Provider 目录及来源查询、spec 生成、资源和变量引用、集合及嵌套属性、离线 mock 和报告、有限轮次修复、重复诊断、并发保护、失败恢复及归档构建与许可证检查。Windows 和 Linux 各通过 96 个顶层测试，0 个失败，0 个跳过。

| 预编译 Skill 实测 | Windows run ID | WSL Linux run ID |
| --- | --- | --- |
| ECS 与安全组工程离线 mock，1/1 | `46525527c9e65efec9674bfba2208bc9` | `51390c96012fc9176d4907370000d18a` |
| 子网错连 VPC，第一轮退出 1 | `5b1d6d6c68746783bf4e12b6c4c1ba5b` | `07a24de383da3be22080470de9553540` |
| VPC 引用纠正，第二轮 1/1 | `1ff87bbc27348b9c341215b44a1c0953` | `dc75c576519fa5c370f31c4efd01be30` |

Windows 首次预编译 CLI 修复试验在发布候选工程目录时遇到一次重命名拒绝，会话保留了工作区故障证据。新的工作目录和同等目录深度的复测均通过。Linux 首轮有三项测试因夹具目录缺失失败，复测将源码中的 VPC 和子网夹具复制到临时测试包。

## 模块化交付

使用现有 ECS 示例 spec 构造三模块交付样例。根目录单独包含版本、Provider、模块调用、变量和输出声明，并提供 `terraform.tfvars.example`。ECS 通过 `CreateVpcAndSubnets`、`CreateSecgroupAndRule` 的输出关联指定子网和安全组。

Windows 和 WSL Linux 使用内容一致的 17 个 `.tf` 文件。两端均用真实 Terraform 0.12.31 与包内 HCS Provider 2.4.29 完成格式检查、本地初始化和 `validate -json`，返回 `valid=true`、0 个错误和 0 个警告。模块化检查覆盖配置语法与 Provider Schema。原有 mock 结果对应同一份 spec 的扁平工程，真实 HCS 租户 `plan` 和 `apply` 属于另行验收范围。

原始本地记录保存在 `runs/output-standard-regression/`，包括测试日志、验证结果和跨平台文件摘要。
