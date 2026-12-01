# 资源目录与工程生成

## Provider Schema 作为字段依据

目录基于固定 Terraform 及 HCS Provider 运行组合执行 `terraform providers schema -json` 得到的导出文件。目录加载时先检查包清单中的工具版本，再校验 Schema 文件摘要，随后读取 `registry.terraform.io/huaweicloud/hcs` 对应的内容。日常 `catalog list` 和 `catalog show` 直接读本地文件。[目录加载实现](../internal/catalog/catalog.go)

目录可查询 198 类资源和 80 类数据源，每个条目带 Schema JSON Pointer。VPC、子网、安全组、安全组规则和 ECS 等首批条目还带 Provider 2.4.29 源码归档中的文档和实现路径。字段组合、服务端限制等补充说明保留出处。目录覆盖率只描述可查询的类型，端到端验收范围见场景证据。[来源映射](../internal/catalog/sources.go) · [M4 验收](../reports/m4p-final-acceptance.md)

## spec v1 到 HCL

`spec.json` 用 `schema_version` 固定契约版本，通过 `resources[]` 描述资源类型、逻辑 ID、属性和重复块，通过 `variables` 声明环境输入。Agent 将 spec 写到包外，CLI 用 Provider Schema 校验资源类型、属性、块和引用。以子网为例，`"vpc_id": {"$ref": "edge.id"}` 表达对逻辑 ID 为 `edge` 的 VPC 的依赖，生成 HCL 遍历表达式。参数值 `{"$var": "image_id"}` 则生成 `var.image_id`，保留客户环境输入。支持的类型、引用和嵌套结构见 [spec v1](../skill/references/spec-v1.md)。

生成器以稳定顺序输出部署用的 `main.tf`、离线验证用的 `mock.tftest.hcl` 与 `.terraform.lock.hcl`，以及 `generation-report.json` 和 `README.md`。`main.tf` 使用 Terraform 0.12.31 的约束和 HCS Provider 2.4.29 的字符串版本声明。文件先写入目标目录旁的临时目录，写完后重命名发布。调用时选用新的输出路径，已存在的路径会返回错误。[spec 解析与校验](../internal/generate/spec.go) · [工程渲染](../internal/generate/generate.go)

## 指定 mock 值与断言

生成的测试采用默认 `mock_provider "hcs"` 和显式 `command = plan`。测试为各资源分配独立且可重复的 mock ID，为变量提供测试值。若子网误连另一 VPC，两者的 mock ID 不同，关于子网归属的断言会失败，即使两条 Terraform 引用都能解析。

生成器按 Schema 类型为支持的字段生成断言。列表保留顺序和重复项，set 按成员语义比较。相关集合检查覆盖额外成员，嵌套 set 用可验证的属性投影表达关系。[渲染实现](../internal/generate/generate.go) · [集合回归](../cmd/hcs-tf/generate_collections_test.go)

直接生成的测试表达该输入 spec 的期望。进入修复会话后，以客户独立确认的 spec 生成的测试为准，且候选资源地址集合需要与已确认集合一致。[离线验证与修复](validation-and-repair.md)

## 可复用样例

- [VPC 与子网](../examples/spec-v1-vpc-subnet.json) 演示明确的网络归属。
- [VPC、子网、安全组与 ECS](../examples/spec-v1-secgroup-ecs.json) 演示网络、实例与安全组引用以及环境变量输入。
