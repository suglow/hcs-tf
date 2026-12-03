# ECS 启动镜像的来源与选择

提问时先解释 `image_id` 决定这台 ECS 从哪个镜像启动，并主动提供“教我在 HCS 界面查镜像 ID”。客户选择后，按[参数查询指引](parameter-help.md)带他定位镜像，收到并确认 ID 后走下方固定值流程。

先确认这台 ECS 的启动镜像通过哪种方式取得：由客户给出目标环境的固定镜像 ID，或由部署工程在目标区域和项目中查询 IMS。选择查询时，记录客户批准的筛选字段、实际值以及“恰好匹配一个镜像”的要求。生成部署文件前回显所选方式和参数，保存客户批准的快照。将选择记录到交付的 `DEPLOYMENT-MAP.md`，并在 `OPERATIONS.md` 写明对应的输入和失败处理办法。

以下片段以 Terraform 0.12.31 和 HCS Provider 2.4.29 为目标。先运行 `hcs-tf catalog show hcs_ims_images --kind data-source --json` 和 `hcs-tf catalog show hcs_ecs_compute_instance --json` 核对字段。`hcs_ims_images` 的查询结果在 `images` 列表中，每个元素的 `id` 才能供 ECS 启动。顶层 `data.hcs_ims_images.selected.id` 是整个查询的标识。

## 选择一种根模块配置

按确认结论，从下面两段中选一段写入根目录 `image-selection.tf`。两种方式都将最终 ID 放入 `local.selected_image_id`。

### 客户提供固定镜像 ID

将已确认的实际镜像 ID 写入交付根目录的 `terraform.tfvars`，变量名为 `image_id`。本配置无需 IMS 查询权限。

<!-- template: fixed -->
```hcl
# 复用客户已在目标项目中确认的启动镜像。
variable "image_id" {
  description = "客户批准并写入部署参数的镜像 ID，供本次 ECS 启动。"
  type        = string
}

locals {
  selected_image_id = var.image_id
}
```

### 由部署工程查询 IMS

本例按精确名称 `image_name` 和可见性 `image_visibility` 查找。将客户批准的这两项实际值写入交付根目录的 `terraform.tfvars`。其他交付按客户确认的字段选用，如 `owner`、`architecture` 或 `os_version`，同步调整变量、正式参数、查询和回归断言。记录 Provider 使用的区域和项目；相同名称在不同环境可能对应不同结果。

<!-- template: ims -->
```hcl
# 在当前 HCS Provider 的环境中查找符合已确认条件的启动镜像。
variable "image_name" {
  description = "客户批准并写入部署参数的 IMS 镜像精确名称。"
  type        = string
}

variable "image_visibility" {
  description = "客户确认的镜像可见性，例如 private 或 public。"
  type        = string
}

data "hcs_ims_images" "selected" {
  name       = var.image_name
  visibility = var.image_visibility
}

locals {
  image_ids = data.hcs_ims_images.selected.images[*].id

  # 只有唯一结果可以使用索引 0。其他数量生成带实际匹配数的键，让 0.12 的计划在取值时失败。
  image_selection_key = length(local.image_ids) == 1 ? "unique" : format("IMS expected exactly one image, matched %d", length(local.image_ids))
  index_for_selection = { unique = 0 }
  selected_image_id   = local.image_ids[local.index_for_selection[local.image_selection_key]]
}
```

计划若在 `local.image_selection_key` 处出现 `Invalid index`，检查诊断中的 `matched N`。`0` 表示当前环境没有符合条件的可见镜像，核对区域、项目、镜像名称、可见性和查询权限。大于 `1` 时请客户确认可进一步区分镜像的字段，或确认具体 ID 后改用固定方式。若 Provider 在读取 IMS 时直接返回错误，先按原始诊断处理权限或服务问题。

## 将选择结果接到实际 ECS

下面的最小示例展示根目录 `main.tf` 与 `Modules/CreateECS/main.tf` 的完整连接。已有工程沿用原来的实例键、子网和安全组关联、磁盘及其他已确认的配置，在相应模块调用中传递 `local.selected_image_id`。批量 ECS 若采用不同选择，按稳定的业务键分别传递相应 ID。

<!-- template: main.tf -->
```hcl
# 将本次选择的镜像和实例参数交给创建 ECS 的子模块。
variable "server" {
  description = "实例名称、规格 ID、可用区和已确认的网络 ID。"
  type = object({
    name              = string
    flavor_id         = string
    availability_zone = string
    network_id        = string
  })
}

# 镜像来源在根模块确定，子模块接收最终的启动镜像 ID。
module "CreateECS" {
  source   = "./Modules/CreateECS"
  server   = var.server
  image_id = local.selected_image_id
}
```

<!-- template: Modules/CreateECS/main.tf -->
```hcl
# 创建使用根模块指定镜像、规格和网络的 ECS。
variable "image_id" {
  description = "根模块选定的 ECS 启动镜像 ID。"
  type        = string
}

variable "server" {
  description = "根模块传入的实例名称、规格 ID、可用区及网络 ID。"
  type = object({
    name              = string
    flavor_id         = string
    availability_zone = string
    network_id        = string
  })
}

# 在指定网络中创建实例，并使用本次选定的镜像启动。
resource "hcs_ecs_compute_instance" "server" {
  name              = var.server.name
  flavor_id         = var.server.flavor_id
  availability_zone = var.server.availability_zone
  image_id          = var.image_id

  network {
    uuid = var.server.network_id
  }
}
```

根目录和 `Modules/CreateECS` 的 `versions.tf` 均使用下面的版本声明。根模块另按已确认的部署环境配置 HCS Provider，子模块继承该配置。实际交付的文件布局和操作说明遵循[部署工程规范](terraform-output-standard.md)。

<!-- template: versions.tf -->
```hcl
# 使用交付目标支持的版本声明语法。
terraform {
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
  }
}
```

## 变更取值方式与验收

切换镜像来源会改变本版部署参数及 ECS 的取值路径。先回显更新后的清单，等客户针对本版单独回复 `确认开始生成`，再执行下面的修改和验证。

1. **替换来源。** 客户改变取值方式时，重新确认受影响的参数行，更新独立批准快照。从固定 ID 改为查询时，从根模块、正式 `terraform.tfvars` 和已有的参数示例中移除手工 `image_id`，写入已确认的筛选输入。反向切换时删除 IMS 数据块、筛选变量、对应赋值和查询专用的 `locals`，恢复已确认的根 `image_id`。子模块的 `image_id` 仍接收最终选择。同步更新资源定位表、操作说明与测试用例，然后运行 `hcs-tf inputs check --project <部署根目录> --confirmed <独立批准快照.json> --json`，核对当前变量声明、赋值与批准快照。
2. **验证扁平模型。** spec v1 通过 `{"$var":"image_id"}` 表示扁平 ECS 的输入。查询方式下，扁平 mock 提供合成的测试值，验证 ECS 的参数绑定。将实际部署的过滤条件和唯一性要求记录在确认清单中，交付工程按上面的数据源表达，避免把扁平 mock 值带入部署 `tfvars`。
3. **验证实际部署代码。** 先用 Terraform 0.12.31 和本地 HCS 2.4.29 插件执行 `fmt -check -recursive`、本地 `init`、`validate -json`。在单独的临时副本内，仅将根与子模块的版本声明改为测试用 Terraform 1.17.1、`source = "huaweicloud/hcs"`、`version = "= 2.4.29"`，使用包内镜像目录和锁文件离线初始化。保留真实的模块调用、筛选表达式和 ECS 资源代码。
4. **检查计划。** 在副本中使用 `mock_provider "hcs"`、`command = plan` 及 `override_during = plan`。固定方式仅传手工 ID，核对计划中实际 ECS 的 `image_id`。查询方式对实际的数据源地址使用 `override_data`，分别给 `images` 提供一个、零个、两个含不同 `id` 的元素，并把查询的顶层 `id` 设为另一个值。一个匹配时检查实际 ECS 的计划值等于该元素的 `id`，零个与两个匹配时须各自计划失败并指出匹配数。在同一工程切换两种方式，仅传当前方式所需的输入再验证。记录测试范围、工具版本、预期失败诊断及通过数；目标租户中真实可见的镜像由操作员在获准执行计划时确认。

以下 `image.tftest.hcl` 可直接放入查询方式的临时验证副本。此处均为离线测试数据。若实际查询位于子模块，`override_data.target` 使用该数据源的完整模块地址。在根模块测试中移除直接读取子模块内部数据源的筛选断言，另在子模块作用域中测试筛选参数；根工程仍须核对实际 ECS 的计划值。

<!-- template: image.tftest.hcl -->
```hcl
mock_provider "hcs" { override_during = plan }

override_data {
  target          = data.hcs_ims_images.selected
  override_during = plan
  values = {
    id     = "test-query-id"
    images = [{ id = "22222222-2222-4222-8222-222222222222" }]
  }
}

run "image_selection" {
  command = plan

  assert {
    condition     = data.hcs_ims_images.selected.name == var.image_name && data.hcs_ims_images.selected.visibility == var.image_visibility
    error_message = "IMS must use the confirmed name and visibility."
  }
}
```

执行 `terraform test -filter=image.tftest.hcl -verbose -json`。在 `test_plan.resource_changes` 中用交付定位表的实际 ECS 地址找到资源，本例为 `module.CreateECS.hcs_ecs_compute_instance.server`。检查该项 `change.after.image_id` 是否为 `22222222-2222-4222-8222-222222222222`。将 `images` 依次改为 `[]` 和含两个不同 `id` 的对象列表，分别独立运行同一命令。两次均应退出 `1`，并可在 `diagnostic` 中分别找到 `matched 0` 和 `matched 2`。固定方式的副本删除整个 `override_data` 块和 `run` 中的筛选断言，保留 `mock_provider` 与 `command = plan`。核对实际 ECS 的 `change.after.image_id` 是否与批准的固定 ID 一致。
