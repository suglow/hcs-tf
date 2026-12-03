# web-r1 · 应用子网部署架构

在教学区域 `training-region` 复用一个 VPC，新建一个名为 `web` 的子网。请核对图中的 VPC ID、子网归属、网段和网关是否符合预期。

![web 子网接入已有 VPC，节点标有实际规划的网段和网关](ARCHITECTURE.svg)

[打开可放大的离线架构图](ARCHITECTURE.svg)

| 图中对象 | 本版代码与取值 |
| --- | --- |
| 既有 VPC | `provider.tf` 使用区域 `training-region`。根模块将 `existing_vpc_id` 传给子模块，子网的 `vpc_id` 指向 `11111111-2222-4333-8444-555555555555`。 |
| 新建子网 `web` | `module.CreateSubnets.hcs_vpc_subnet.application["web"]` 使用业务键作为名称。CIDR 为 `10.60.1.0/24`，网关为 `10.60.1.1`。子网 ID 将在部署后生成。 |

本例使用随包的 `confirmed-subnet/confirmed-inputs.json` 批准记录。图中取值来自部署目录的正式参数，连接按根模块调用和子模块的资源属性核对。[正式参数](terraform.tfvars) · [根模块](main.tf) · [子网资源](Modules/CreateSubnets/main.tf)
