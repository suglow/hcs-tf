# HCS Terraform 输出规范

客户核对本版完整清单并单独回复 `确认开始生成` 后，按以下规范写入根模块、`Modules/` 子模块和正式参数文件。资源、配置值和依赖关系须与确认模型一致。[生成前的对话流程](input-confirmation.md#何时开始生成)

## 文件布局

```text
deployment/
├── versions.tf
├── provider.tf
├── main.tf
├── variables.tf
├── outputs.tf
├── terraform.tfvars             # 正式交付，按客户批准的值生成
├── ARCHITECTURE.svg             # 本版部署架构图，可离线打开
├── ARCHITECTURE.md              # 审核页，嵌入并链接同目录的 SVG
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
| `terraform.tfvars` | 正式交付件。按网络、计算等业务分组，用注释说明实例与用途。逐项写入客户批准的根变量赋值，保留集合键、类型和层级。如经确认无需显式赋值，仍交付含原因注释的文件。可另附教学用 `terraform.tfvars.example`。 |
| `DEPLOYMENT-MAP.md` | 记录交付编号、确认规格版本、目标版本及验证 run ID。用表格把业务资源、Terraform 地址、代码位置、关键输入来源和依赖对应起来。 |
| `ARCHITECTURE.svg` 和 `ARCHITECTURE.md` | 每版必交。SVG 标明最终部署工程中新建和复用的对象、实际连接及各实例的关键参数。审核页以相对路径嵌入并链接同目录的 SVG。 |
| `OPERATIONS.md` | 写明工作目录、初始化方式、正式参数文件和批准版本、计划审核及反馈采集方法。提醒操作员核对额外的 `-var`、`-var-file` 和影响缺省值的 `TF_VAR_*`，变更输入后重新确认和检查。按平台带上 [人工采集命令](online-feedback.md)。 |

保留 `Modules/` 大写和模块目录的准确大小写。以 `source = "./Modules/CreateVpcAndSubnets"` 为例，路径在 Windows 和 Linux 都应能定位到同一模块。

用目标 Terraform 的 `fmt` 统一缩进和对齐。

## 可读性与代码注释

本节适用于交付给用户部署的每个 `.tf` 文件，包括单文件交付和修复后的工程。使用交付对象容易理解的语言，把注释放在相关代码上方，使读者可以就地理解配置。

- 每个文件开头用一句注释说明职责。为每个模块调用和独立资源组说明业务用途。涉及既有资源时，在引入 ID 的变量或引用处写清复用的是哪类资源、ID 由谁提供，以及当前配置会新建什么。
- 在关键表达式附近解释设计意图。`for_each` 应说明键来自哪里、如何对应其他模块的输入或输出、改键是否会改变资源地址。为复杂转换、跨模块依赖和关键约束补充原因，例如为什么只能把子网接到指定 VPC，或为什么必须保留某个端口范围。
- 根模块和子模块的每个 `variable` 与 `output` 都应有准确的 `description`。输入写清业务含义，按需注明单位、取值约束和提供方。输出写清用途和映射的键。配置是待提供还是已有默认值，以实际声明为准。
- 优先解释代码里看不出来的原因和修改影响。简单赋值直接用清楚的名称表达。注释不写真实凭证或客户敏感值。修复或调整代码时同步更新受影响的注释和 `description`。

下面的示例使用操作员提供的既有 VPC ID，只在该 VPC 中创建应用子网。

```hcl
# 管理现有 VPC 中的应用子网，并提供子网 ID 供后续模块使用。
variable "existing_vpc_id" {
  description = "部署人员提供的现有 VPC ID。应用子网将在该 VPC 中创建。"
  type        = string
}

variable "application_subnets" {
  description = "按稳定的业务名称列出应用子网，提供各自的 CIDR 和网关 IP。"
  type = map(object({
    cidr       = string
    gateway_ip = string
  }))
}

# 只创建应用子网，沿用已确认的 VPC。
resource "hcs_vpc_subnet" "application" {
  # 键用于子网名称和 Terraform 资源地址。更名会改变资源地址。
  for_each = var.application_subnets

  name       = each.key
  cidr       = each.value.cidr
  gateway_ip = each.value.gateway_ip
  vpc_id     = var.existing_vpc_id
}

output "subnet_infos" {
  description = "按应用子网名称索引的子网 ID，供 ECS 等模块按同名键查找。"
  value       = { for name, subnet in hcs_vpc_subnet.application : name => { id = subnet.id } }
}
```

## 资源与连接

- 在资源块中用业务名称或确认过的逻辑键建立 `for_each` 映射。重复名称合法时用父资源键与子资源键组成复合键。下游查找与输出映射使用同一套键。
- 嵌套输入可用 `locals` 和 `flatten` 整理，保留父资源键。必要时在根模块用 `merge` 补入从模块输出得到的 ID。比如用 `module.CreateVpcAndSubnets.vpc_subnet_infos[subnet_key].id` 查找明确指定的子网。核对键存在且只有一个对应资源。
- 用资源属性或模块输出表达本工程内的依赖。已有网络、子网、安全组等资源由客户选择提供 ID，或在对应数据源支持时按确认条件查询。遇到不明确的连接、取值或来源时当轮询问客户。
- 保留客户指定的参数和关联。例如只有客户确认网关采用网段第一个可用地址时，才用 `cidrhost(cidr, 1)` 推导。清楚标明新建资源与引用既有资源，避免从示例继承多余模块或规则。
- 局部值按含义命名。把跨模块的键转换集中在根模块 `locals`，保留 `for_each` 的业务键并在资源定位表里写明实例地址。对必须找到的 ID 使用明确的索引，避免通过空字符串或默认对象掩盖缺失关系。
- 参数说明写清单位、允许值和是否必填。在目标 Terraform 支持时用合适的输入检查提前发现配置问题。为 Terraform 0.12.31 的交付在文档中列出核对项，例如子网网段、引用键和端口范围。只在输出中提供交接所需的非敏感值。

### 资源定位表

如果把前面的子网示例放进 `CreateVpcAndSubnets` 模块，可以按下表定位。实际交付使用工程里的地址、实例键和输入。既有资源记录参数名和使用位置。

| 业务资源 | Terraform 地址 | 代码位置 | 输入与依赖 |
| --- | --- | --- | --- |
| 应用子网 | `module.CreateVpcAndSubnets.hcs_vpc_subnet.application["application"]` | `Modules/CreateVpcAndSubnets/main.tf` | 实例键来自 `var.application_subnets["application"]`，VPC 通过 `var.existing_vpc_id` 复用。 |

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
2. 逐个打开交付的 `.tf` 文件。仅看代码与注释，应能说明文件和模块负责什么、哪些资源会新建或复用、关键输入从哪里来，以及键或依赖变更会影响什么。补齐缺失说明并修正与代码不符的注释和 `description`。
3. 保留 `hcs-tf` 生成的扁平验证工程、断言和报告。它的离线 mock 结果对应扁平工程。模块调用、根 Provider 配置和 `tfvars` 需要在部署工程中单独核验。
4. 若已有客户批准的目标 Terraform 和固定 HCS 本地插件，对模块化部署目录执行格式检查、本地初始化和静态校验，并记录结果。Terraform 0.12.31 使用 `terraform fmt -check -recursive`、`terraform init -backend=false -input=false -plugin-dir=<本地插件目录>`、`terraform validate -json`。缺少目标运行时或模块静态检查证据时，列出具体待验项。真实计划和部署单独授权。
5. 以客户先前批准的独立 JSON 为依据，运行 `hcs-tf inputs check --project <部署根目录> --confirmed <确认记录目录/confirmed-inputs.json> --json`。检查实际 `terraform.tfvars`；失败时定位到对应参数，查看原始确认记录并纠正。不得从待验文件反向制作批准依据。检查已批准的默认值及其实际声明，逐项跟踪资源和实例键到最终消费字段，特别核对多台 ECS 的网络和镜像绑定。交付说明列出正式参数文件路径及检查结果。
6. 打开 `ARCHITECTURE.md` 和引用的图，在最终代码中逐一核对实例、连线和取值。图缺失、打不开或仍显示旧版配置时，先补齐再交付。随工程展示本版图并请客户审核。[架构图审核流程与示例](deployment-diagram.md)

采用变量声明中的默认值时，交付检查加上 `--confirmed-defaults <确认记录目录/confirmed-defaults.json>`。分别记录写入 `terraform.tfvars` 的显式值和客户批准使用的声明默认值。[记录采用的默认值](input-confirmation.md#记录采用的默认值)
