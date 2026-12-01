# HCS Terraform Skill 使用教程

这份教程使用 `0.1.0-m4p` 候选包，适合初次使用 HCS Terraform Skill 的客户和工程师。四个案例依次练习从需求生成网络工程、从架构图建模、在既有 VPC 中新建子网，以及修复连错 VPC 的工程。可以把各案例的需求交给 Agent，也可以在终端复现已有样例。

## 开始前

选择 Windows AMD64 ZIP 或 Linux AMD64 tar.gz。用宿主 Agent 支持的方式加载解压目录中的 `SKILL.md`，保留它和同目录的 `references/`、`examples/`、`bin/`、`bundle/`、`manifests/`。也可以把 `SKILL.md` 的绝对路径告诉能够读取文件并执行本地命令的 Agent。让 Agent 把工程和报告保存到解压目录之外。

客户机无需安装 Terraform、HCS Provider、Go、Python 或 Docker。离线练习不需要 HCS 凭证，需要允许 Terraform 与内置 Provider 通过本机回环通信。归档格式和 SHA256 见 [M4 验收报告](../reports/m4p-final-acceptance.md)。

在**最终归档所在目录**打开终端，选对应平台执行一次。后续案例在同一个终端中执行。重做案例时，从解压步骤创建新的工作目录。

**Windows PowerShell**

```powershell
$lesson = Join-Path (Get-Location).Path ("hcs-lesson-" + [guid]::NewGuid().ToString("N"))
$pkg = Join-Path $lesson 'package'
$work = Join-Path $lesson 'work'
New-Item -ItemType Directory -Path $work -Force | Out-Null
Expand-Archive -LiteralPath './hcs-terraform_0.1.0-m4p_windows_amd64.zip' -DestinationPath $pkg
Set-Alias -Name hcs-tf -Value (Join-Path $pkg 'bin/windows_amd64/hcs-tf.exe')
Set-Location $work
```

**Linux shell**

```sh
lesson="$(mktemp -d "$PWD/hcs-lesson.XXXXXX")"
pkg="$lesson/package"
mkdir -p "$pkg" "$lesson/work"
tar -xzf ./hcs-terraform_0.1.0-m4p_linux_amd64.tar.gz -C "$pkg"
export PATH="$pkg/bin/linux_amd64:$PATH"
cd "$lesson/work"
```

两端执行相同的检查。

```text
hcs-tf version --json
hcs-tf doctor --json
```

`version` 输出 CLI、Terraform、Provider 版本和平台。`doctor` 校验包内运行时，并尝试从本地镜像加载 Provider。两条命令返回 0 后继续。如果自检失败，查看 JSON 中的 `stage` 和 `detail`，先确认平台、解压是否完整以及本机回环是否可用。

## 案例 1　从文字需求生成 VPC 和子网

把这段话发给 Agent。

> 请使用 HCS Terraform Skill。新建两个 VPC，`edge` 的 CIDR 为 `10.40.0.0/16`，`compute` 的 CIDR 为 `10.41.0.0/16`。在 `edge` 中新建 `application` 子网，CIDR 为 `10.40.1.0/24`，网关为 `10.40.1.1`。先查包内目录核对字段，再保存 spec、生成工程并做离线 mock plan。请返回工程目录、通过用例数和报告路径。

如果想跳过手工建模，可用包内同场景 spec 复现。

```text
hcs-tf catalog list --json
hcs-tf catalog show hcs_vpc_subnet --json
hcs-tf generate --spec "$pkg/examples/spec-v1-vpc-subnet.json" --out case1-project --json
hcs-tf validate --project case1-project --out runs --json
```

### 实际生成的 `case1-project/main.tf`

以下是用最终包运行上述命令生成的完整文件。

```hcl
terraform {
  required_version = "= 1.17.1"

  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}

resource "hcs_vpc" "edge" {
  cidr = "10.40.0.0/16"
  name = "edge"
}

resource "hcs_vpc" "compute" {
  cidr = "10.41.0.0/16"
  name = "compute"
}

resource "hcs_vpc_subnet" "application" {
  cidr       = "10.40.1.0/24"
  gateway_ip = "10.40.1.1"
  name       = "application"
  vpc_id     = hcs_vpc.edge.id
}
```

目录显示 HCS Provider 支持的类型和字段。检查 `application.vpc_id` 是否引用 `hcs_vpc.edge.id`。工程还包含锁文件、`mock.tftest.hcl`、`generation-report.json` 和交付说明。验证预期 `status=passed`、`stage=test`、`expected=1`、`passed=1`。这里的 1/1 是一个 mock plan 测试用例，覆盖其中的多条断言。输出中 `report` 指向持久化验证报告。

`validate` 也可验证已有的本地扁平 HCS 工程。已有工程需要固定版本的 HCS Provider，以及放在根目录或 `tests/`、显式运行 `command = plan` 的 HCS mock 测试。[验证边界](validation-and-repair.md)

## 案例 2　从架构图生成 ECS 和安全组

把这段 Mermaid 图交给 Agent，并明确图中箭头表示资源引用或挂载关系。

```mermaid
flowchart LR
    App["application 子网"] --> Edge["edge VPC"]
    Data["data 子网"] --> Edge
    ECS["server ECS"] --> App
    ECS --> Web["web 安全组"]
    HTTP["入站 TCP 80"] --> Web
    Admin["admin 安全组暂不挂载"]
```

同时提供数值和环境边界。图能表达关系，CIDR、开放来源和租户参数仍需要确认。

> VPC 地址段用 `10.50.0.0/16`，两个子网分别用 `10.50.1.0/24` 和 `10.50.2.0/24`，网关取各自的 .1。按随包教学样例给 `web` 配置 TCP 80 入站和 `0.0.0.0/0` 来源，`admin` 暂不挂载。系统盘类型用 `business_type_01`，大小 40 GiB。镜像、规格、可用区保留为输入变量。生成后只执行离线验证，列出真实部署前待确认的值和入站来源。

随包样例可复现该场景。

```text
hcs-tf catalog show hcs_ecs_compute_instance --json
hcs-tf catalog show hcs_networking_secgroup_rule --json
hcs-tf generate --spec "$pkg/examples/spec-v1-secgroup-ecs.json" --out case2-project --json
hcs-tf validate --project case2-project --out runs --json
```

### 实际生成的 `case2-project/main.tf`

以下是用最终包运行上述命令生成的完整文件。

```hcl
terraform {
  required_version = "= 1.17.1"

  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}

variable "availability_zone" {
  type        = string
  description = "Approved availability zone"
}

variable "flavor_id" {
  type        = string
  description = "Approved HCS ECS flavor identifier"
}

variable "image_id" {
  type        = string
  description = "Approved HCS image identifier"
}

resource "hcs_vpc" "edge" {
  cidr = "10.50.0.0/16"
  name = "edge"
}

resource "hcs_vpc_subnet" "application" {
  cidr       = "10.50.1.0/24"
  gateway_ip = "10.50.1.1"
  name       = "application"
  vpc_id     = hcs_vpc.edge.id
}

resource "hcs_vpc_subnet" "data" {
  cidr       = "10.50.2.0/24"
  gateway_ip = "10.50.2.1"
  name       = "data"
  vpc_id     = hcs_vpc.edge.id
}

resource "hcs_networking_secgroup" "web" {
  description = "Web traffic"
  name        = "web"
}

resource "hcs_networking_secgroup" "admin" {
  description = "Administrative access"
  name        = "admin"
}

resource "hcs_networking_secgroup_rule" "allow_http" {
  direction         = "ingress"
  ethertype         = "IPv4"
  port_range_max    = 80
  port_range_min    = 80
  protocol          = "tcp"
  remote_ip_prefix  = "0.0.0.0/0"
  security_group_id = hcs_networking_secgroup.web.id
}

resource "hcs_ecs_compute_instance" "server" {
  availability_zone  = var.availability_zone
  flavor_id          = var.flavor_id
  image_id           = var.image_id
  name               = "server"
  security_group_ids = [hcs_networking_secgroup.web.id]
  system_disk_size   = 40
  system_disk_type   = "business_type_01"
  network {
    uuid = hcs_vpc_subnet.application.id
  }
}
```

预期 mock plan 通过 1/1。交付前检查网卡引用 `application` 子网、ECS 挂载 `web` 组以及 TCP 80 规则属于 `web`。确认镜像、规格、可用区仍是变量。真实部署使用客户批准的镜像、规格、可用区、磁盘类型和入站来源。

## 案例 3　在既有 VPC 中新建子网

给 Agent 明确的管理边界。

> 生产 VPC 已存在，由原团队管理。请只生成一个新子网，用字符串变量 `existing_vpc_id` 接收原团队提供的 VPC UUID。在离线练习里用 `10.60.1.0/24` 和网关 `10.60.1.1`，实际网段和目标项目待客户确认。交付前请确认 HCL 中只有新子网资源，没有 VPC 创建声明。

也可将下列内容保存到当前工作目录的 `existing-vpc.json`。

```json
{
  "schema_version": 1,
  "name": "application-in-existing-vpc",
  "variables": {
    "existing_vpc_id": {"type": "string"}
  },
  "resources": [
    {
      "logical_id": "application",
      "type": "hcs_vpc_subnet",
      "arguments": {
        "name": "application",
        "cidr": "10.60.1.0/24",
        "gateway_ip": "10.60.1.1",
        "vpc_id": {"$var": "existing_vpc_id"}
      }
    }
  ]
}
```

```text
hcs-tf generate --spec existing-vpc.json --out case3-project --json
hcs-tf validate --project case3-project --out runs --json
```

### 实际生成的 `case3-project/main.tf`

以下是用最终包运行上述命令生成的完整文件。

```hcl
terraform {
  required_version = "= 1.17.1"

  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}

variable "existing_vpc_id" {
  type = string
}

resource "hcs_vpc_subnet" "application" {
  cidr       = "10.60.1.0/24"
  gateway_ip = "10.60.1.1"
  name       = "application"
  vpc_id     = var.existing_vpc_id
}
```

预期 mock plan 通过 1/1。这里唯一的 `resource` 是子网，`vpc_id` 通过变量引用既有 VPC。mock 测试使用样例变量值。真实部署前提供 VPC UUID，并核对它的租户、区域和 CIDR，以及新子网地址段是否可用。

如果客户的意图是**接管既有 VPC**，应另走状态导入流程，并审阅真实 `terraform plan`。同名 VPC 不会自动绑定到当前 Terraform state。当前 Skill 支持以上变量引用方式，状态导入属于独立部署步骤。[Terraform 导入现有资源](https://developer.hashicorp.com/terraform/language/import/single-resource)

## 案例 4　发现并修复子网连错 VPC

沿用案例 1。客户确认 `application` 属于 `edge`，但第一版候选把 `vpc_id` 指向了 `compute.id`。两个 VPC 都在工程中，引用可以合法解析。修复会话需用独立的确认 spec 才能判断它是否连到了正确的 VPC。

1. 将包内 `examples/spec-v1-vpc-subnet.json` 复制到工作目录，另存为 `wrong-vpc.json`。只把子网 `vpc_id` 里的 `"edge.id"` 改成 `"compute.id"`，保留其他字段。
2. 用未改动的包内 spec 建立确认基线，提交错误候选。

```text
hcs-tf repair init --expected-spec "$pkg/examples/spec-v1-vpc-subnet.json" --intent "application subnet belongs to edge VPC" --out case4-session --json
hcs-tf repair run --session case4-session --spec wrong-vpc.json --json
```

第一条命令预期返回 0 和 `status=ready`。错误候选预期返回 1，在 `test` 阶段失败，`status=needs_repair`。打开 `case4-session/session.json`，通过本轮 `report` 找到失败断言。

本教学案例的正确候选与基线内容相同，因此可直接用样例提交第二轮。实际修复应保留每轮候选，修改候选里的错误引用。

```text
hcs-tf repair run --session case4-session --spec "$pkg/examples/spec-v1-vpc-subnet.json" --json
```

预期返回 0，`status=passed`、`round=2`，验证通过 1/1。保存 `handoff.json` 以及其中引用的两个轮次报告。若连续两轮诊断相同且候选无实质变化，或第三轮仍失败，依照 `handoff_reason` 转人工。退出码 2 时先看具体工作区或运行时诊断。若保存会话失败，排除故障后可以用同一候选重试原轮次。[修复协议](../skill/references/repair-protocol.md)

### 两轮实际生成的 HCL 对比

下面是 `round-1/project/main.tf` 和 `round-2/project/main.tf` 的唯一差异，位于 `hcs_vpc_subnet.application`。

```diff
-  vpc_id     = hcs_vpc.compute.id
+  vpc_id     = hcs_vpc.edge.id
```

第一轮报告的断言诊断为 `hcs_vpc_subnet.application.vpc_id must reference edge.id.`。第二轮完整的 `main.tf` 与案例 1 展示的文件一致。

## 交付给部署人员

- 交付 spec、生成工程、Provider 锁、mock 测试、验证报告和 `run_id`。做过修复时同时交付 `handoff.json` 及其引用的证据。
- 明确哪些资源由本工程新建，哪些引用已有 ID。注明待客户填写的变量和需要人工核对的租户、网络和安全组条件。
- `mock plan` 通过表示配置和断言在离线环境通过。获准进入部署阶段后，由部署人员在正确租户和 state 中运行并审阅真实 `terraform plan`，核对新建、修改、替换和删除，再决定是否执行 `apply`。
