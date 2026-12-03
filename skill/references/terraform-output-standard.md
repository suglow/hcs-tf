# HCS Terraform 输出规范

部署工程采用样例的根模块与 `Modules/` 子模块布局。按本次已确认的需求选择模块和参数，保持资源、配置值和依赖关系与确认模型一致。

## 文件布局

```text
deployment/
├── versions.tf
├── provider.tf
├── main.tf
├── variables.tf
├── outputs.tf
├── terraform.tfvars.example
├── DEPLOYMENT-MAP.md
├── OPERATIONS.md
└── Modules/
    └── CreateVpcAndSubnets/
        ├── versions.tf
        ├── main.tf
        ├── variables.tf
        └── outputs.tf
```

| 位置 | 内容 |
| --- | --- |
| 根 `versions.tf` | 声明部署 Terraform 版本和 HCS Provider 版本。各模块的 `versions.tf` 使用相同的 Provider 名称和版本要求。 |
| 根 `provider.tf` | 集中配置 `provider "hcs"`。区域、项目、云站点等环境信息来自根变量，身份信息按客户的部署方式注入。子模块继承根 Provider。 |
| 根 `main.tf` | 用相对路径调用本次所需的本地模块。需要转换的输入在 `locals` 中处理，显式传递模块输出及根变量。 |
| 根与子模块 `variables.tf` | 使用 `snake_case`，声明输入类型和用途。重复对象按需要用 `list(object(...))` 或 `map(object(...))`。同一字段传入子模块时保持类型一致。 |
| 根与子模块 `outputs.tf` | 用 `*_infos` 导出调用方需要的 ID、名称和关联属性。批量资源按稳定键返回映射。根模块只转交部署人员或其他工程需要的输出。 |
| `Modules/<Name>/main.tf` | 按职责定义 HCS 资源及本模块内的依赖。模块名和调用名保持一致，沿用 `CreateVpcAndSubnets`、`CreateSecgroupAndRule`、`CreateECS` 等 `Create…` 命名。 |
| `terraform.tfvars.example` | 说明环境输入及其结构。用户确认可交付的非敏感值可集中放到 `terraform.tfvars`。缺失的区域、网段和既有资源 ID 列在交付说明中，凭证由部署方注入。 |
| `DEPLOYMENT-MAP.md` | 记录交付编号、确认规格版本、目标版本及验证 run ID。用表格把业务资源、Terraform 地址、代码位置、关键输入来源和依赖对应起来。 |
| `OPERATIONS.md` | 写明工作目录、初始化方式、参数准备、计划审核和执行阶段的反馈采集方法。根据目标平台带上 [人工采集命令](online-feedback.md) 的相关内容，使操作员可直接从交付物查阅。 |

保留 `Modules/` 大写和模块目录的准确大小写。以 `source = "./Modules/CreateVpcAndSubnets"` 为例，路径在 Windows 和 Linux 都应能定位到同一模块。

用目标 Terraform 的 `fmt` 统一缩进和对齐。注释说明约束或容易弄错的关联，例如一个输入键如何对应到网络 ID。

## 资源与连接

- 在资源块中用业务名称或确认过的逻辑键建立 `for_each` 映射。重复名称合法时用父资源键与子资源键组成复合键。下游查找与输出映射使用同一套键。
- 嵌套输入可用 `locals` 和 `flatten` 整理，保留父资源键。必要时在根模块用 `merge` 补入从模块输出得到的 ID。比如用 `module.CreateVpcAndSubnets.vpc_subnet_infos[subnet_key].id` 查找明确指定的子网。核对键存在且只有一个对应资源。
- 用资源属性或模块输出表达依赖。已存在的网络、子网、安全组或其他资源使用已确认的 ID 输入。未确认的连接应在生成前澄清。
- 保留客户指定的参数和关联。例如只有客户确认网关采用网段第一个可用地址时，才用 `cidrhost(cidr, 1)` 推导。清楚标明新建资源与引用既有资源，避免从示例继承多余模块或规则。
- 局部值按含义命名。把跨模块的键转换集中在根模块 `locals`，保留 `for_each` 的业务键并在资源定位表里写明实例地址。对必须找到的 ID 使用明确的索引，避免通过空字符串或默认对象掩盖缺失关系。
- 参数说明写清单位、允许值和是否必填。在目标 Terraform 支持时用合适的输入检查提前发现配置问题。为 Terraform 0.12.31 的交付在文档中列出核对项，例如子网网段、引用键和端口范围。只在输出中提供交接所需的非敏感值。

### 资源定位表

用实际项目中的地址替换下面的示例。批量资源同时注明实例键如何得到。既有资源记录参数名和使用位置。

| 业务资源 | Terraform 地址 | 代码位置 | 输入与依赖 |
| --- | --- | --- | --- |
| 应用子网 | `module.CreateVpcAndSubnets.hcs_vpc_subnet.this["application"]` | `Modules/CreateVpcAndSubnets/main.tf` | `var.subnets["application"]`，依赖 `edge` VPC |

每次重新交付分配新的交付编号，并记录对应的原编号、代码变更和离线验证 run ID，便于匹配后续日志。

## 版本和环境值

默认部署目标为 Terraform 0.12.31 和 HCS Provider 2.4.29。根模块和子模块用 Terraform 0.12 的 Provider 版本语法。

```hcl
terraform {
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
  }
}
```

样例的 `local/huaweicloud/hcs` 来源地址、`optional(...)` 对象成员、变量的 `sensitive = true` 和 `.terraform.lock.hcl` 属于新版 Terraform 的写法。默认 0.12.31 工程使用固定字段类型，并在参数接口中说明怎样显式传入空集合或其他已确认的缺省值。客户明确选择其他 Terraform 版本时，按目标版本调整语法，并在根模块与子模块使用相同且已确认的 Provider 来源。

示例配置不包含实际站点地址、租户 ID、密钥或真实环境快照。保持证书校验开启，按客户认可的方式注入身份信息。交付文件排除状态、计划缓存和 `.terraform/`。锁文件遵循目标 Terraform 和已确认 Provider 来源。

## 交付检查

1. 对照确认模型检查根目录、模块接口、资源集合、输入参数和跨模块引用。逐项核对部署工程与已验证模型中相应的资源关系。
2. 保留 `hcs-tf` 生成的扁平验证工程、断言和报告。它的离线 mock 结果对应扁平工程。模块调用、根 Provider 配置和 `tfvars` 需要在部署工程中单独核验。
3. 若已有客户批准的目标 Terraform 和固定 HCS 本地插件，对模块化部署目录执行格式检查、本地初始化和静态校验，并记录结果。Terraform 0.12.31 使用 `terraform fmt -check -recursive`、`terraform init -backend=false -input=false -plugin-dir=<本地插件目录>`、`terraform validate -json`。缺少目标运行时或模块静态检查证据时，列出具体待验项。真实计划和部署单独授权。
