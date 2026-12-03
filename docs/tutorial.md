# HCS Terraform Skill 使用教程

如果你准备在对话框里第一次使用这个 Skill，先跟着[从一句需求到交付一个 web 子网](../skill/references/first-deployment.md)操作。那里用同一个例子走完参数确认、看图审核、人工执行和故障反馈。

这份教程使用 Git 仓库内的 HCS Terraform Skill，适合初次使用的客户和工程师。四个案例依次练习从需求生成网络工程、从架构图建模、在既有 VPC 中新建子网，以及修复连错 VPC 的工程。可以把各案例的需求交给 Agent，也可以在终端复现已有样例。

## 正式交付一份确认过的参数文件

假设客户说“在已有生产 VPC 里给 web 建一个子网”，或者发来只标有 VPC 和 web 的架构图。两种输入都会触发同样的追问：具体复用哪个 VPC？希望提供 ID 还是按已支持的条件查询？在哪个区域？子网用什么 CIDR 和网关？已明确的项目直接记录。若客户只说“网关你看着办”，Agent 可以提出候选并说明依据，等待明确选择。

下面使用虚构教学环境。客户决定提供现有 VPC ID，并明确批准 `training-region`、业务键 `web`、CIDR `10.60.1.0/24`、网关 `10.60.1.1` 和样例中的 VPC ID。Agent 回显这版完整清单，等客户单独回复 `确认开始生成`，将答复与这版批准值一起保存，再生成部署目录。可以对照 [独立批准值](../examples/confirmed-subnet/confirmed-inputs.json) 和 [实际交付文件 terraform.tfvars](../examples/confirmed-subnet/deployment/terraform.tfvars)。

安装后，在仓库根目录或其他工作目录中，使用当前平台的包内程序运行以下命令，把尖括号替换为实际路径。这个检查可以直接读取只读 Skill 中的教学工程。

```text
hcs-tf inputs check --project <Skill目录>/examples/confirmed-subnet/deployment --confirmed <Skill目录>/examples/confirmed-subnet/confirmed-inputs.json --json
```

退出码 0 且 `status=passed` 表示正式文件与批准记录的赋值一致。另打开根模块与子模块的 `main.tf`，沿 `application_subnets["web"]` 查看网段和网关如何进入对应的子网，核对 VPC ID。想观察失败，可将部署目录复制到自己的工作目录，仅更改副本中参数文件的网关。再次执行检查时，把 `--project` 改为副本路径，`--confirmed` 仍指向原批准记录。实际客户交付时，批准记录来自客户答复，教学值只用于本例。

下文四个 CLI 案例演示扁平工程的生成、模拟测试和修复。对正式交付，还需按上述流程确认真实输入、生成部署目录并核对参数文件。

多台 ECS 共用一个模块时，用客户确认的业务键逐台核对。例如客户确认 web 接应用子网、ops 接管理子网，即使两个子网 ID 都通过了文件检查，也要在部署工程的离线 mock 计划中按 ECS 资源地址核对实际的 `network.uuid`。

## 开始前

先获取仓库的 `main` 分支。按 [README 中对应 Agent 的命令安装 Skill](../README.md#安装-skill)，或把仓库内 `skill/SKILL.md` 的绝对路径告诉能够读取文件并执行本地命令的 Agent。让 Agent 把工程和报告保存到 Skill 目录之外。

客户机可直接使用仓库内的工具完成离线练习。练习不需要 HCS 凭证，需要允许 Terraform 与内置 Provider 通过本机回环通信。

在**仓库根目录**打开终端，选对应平台执行一次。后续案例在同一个终端中执行。重做案例时，重新创建一个工作目录。

**Windows PowerShell**

```powershell
$pkg = (Resolve-Path './skill').Path
$work = Join-Path (Get-Location).Path ("runs/hcs-lesson-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $work -Force | Out-Null
Set-Alias -Name hcs-tf -Value (Join-Path $pkg 'bin/windows_amd64/hcs-tf.exe')
Set-Location $work
```

**Linux shell**

```sh
pkg="$PWD/skill"
mkdir -p runs
lesson="$(mktemp -d "$PWD/runs/hcs-lesson.XXXXXX")"
export PATH="$pkg/bin/linux_amd64:$PATH"
cd "$lesson"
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
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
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
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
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
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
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

- 给部署人员转交模块化部署目录、资源定位表和人工运行说明。离线侧另行保存 spec、扁平验证工程、Provider 锁、mock 测试、报告及 `run_id`。做过修复时保留 `handoff.json` 及其引用的证据。
- 对照客户确认记录核对新建资源、既有资源 ID 或查询条件。正式交付附根目录的 `terraform.tfvars` 和检查结果。模拟练习中仍未确认的真实部署输入，应先询问客户。
- 部署工程面向 Terraform 0.12.31。部署人员使用经批准的 0.12.31，将当前平台的 HCS Provider 2.4.29 ZIP 解压到本地插件目录，再运行 `terraform init -plugin-dir=<本地插件目录>`。
- `mock plan` 通过表示配置和断言在离线环境通过。获准进入部署阶段后，由部署人员在正确租户和 state 中运行并审阅真实 `terraform plan`，核对新建、修改、替换和删除，再决定是否执行 `apply`。
