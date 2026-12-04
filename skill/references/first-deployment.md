# 从一句需求到交付一个 web 子网

你负责一个 web 应用。网络团队已经建好了 VPC（虚拟私有云），现在需要在里面划出一个子网。下面用同一个例子走完一轮交付，再演练网段冲突时怎样修订。区域、ID 和地址都是教学值。你可以直接跟着看样例文件，也可以在离线工作目录里和 Agent 练习到看图审核这一步。

## 1. 发出第一条需求

按仓库 README 安装后，打开一个可写的项目目录，启动 Agent，加载 `hcs-terraform`。安装命令最后的自检应显示 `"status":"passed"`。如果自检失败，把输出留给 Agent 排查。第一次练习可以这样开场。

> 请使用 hcs-terraform 帮我做一个部署工程。在已有 VPC 里给 web 新建一个子网。缺什么信息就问我，先让我确认要用的值。

如果手里已有架构图，在支持看图的 Agent 里附图，并写“请按图生成。外框是已有 VPC，里面的 web 是要建的子网”。图里已经标明的值会进入待确认清单，标识不清的对象或连线由你说明。

## 2. 回答缺失信息，确认具体取值

**Agent 会问**　“VPC ID 决定新子网会接入哪个已有网络。你可以直接给 ID、让我教你在 HCS 界面查，或让我核对是否支持部署时按条件查询。VPC 在哪个区域？web 要划出哪段地址（CIDR），子网内用哪个 IPv4 地址作网关？如果不确定，我可以解释怎样选。”

如果你回复“先教我查 VPC ID”，Agent 会引导你在目标区域、项目的 VPC 服务里按名称和网段找到网络，打开详情并复制 VPC ID。查到后再确认。创建 ECS 时，也可以用同一句话分别查镜像 ID 和规格 ID。[镜像与规格的完整问答](parameter-help.md)

**你可以回答**　“这是教学环境。区域是 `training-region`，VPC ID 由网络团队提供，用 `11111111-2222-4333-8444-555555555555`。子网就叫 `web`，网段用 `10.60.1.0/24`。网关我还要问一下。”

这时 Agent 会告诉你：“web 子网还有一项待定：默认网关。请网络团队给出 `10.60.1.0/24` 内预留作网关的 IPv4 地址。”你补充“网络团队确认，网关用 `10.60.1.1`”之后，Agent 会复核地址，再对照原需求检查是否漏了其他资源、输入或连接。全部齐备时，你应当看到下面这样的完整清单。

| 参数 | 你要核准的值 | 在工程中用在哪里 |
| --- | --- | --- |
| 区域 `region` | `training-region` | HCS Provider 使用这个区域 |
| 既有 VPC `existing_vpc_id` | `11111111-2222-4333-8444-555555555555`，由你提供 | 新子网的 `vpc_id`，VPC 继续由原团队管理 |
| 子网 `application_subnets["web"]` | 名称 `web`，网段 `10.60.1.0/24`，网关 `10.60.1.1` | 只创建这一个子网，接入上面指定的 VPC |

**Agent 会问**　“这份清单将创建一个 web 子网，复用表中的 VPC。还有哪项要改吗？如果全部无误，请单独回复：确认开始生成”

如果有一项还不确定，直接指出那一行。即使你说“网关没问题，继续”，Agent 也会保留已核准的值，等你决定是否启动本版生成。清单全部符合预期时，把下面六个字作为单独一条消息发送。

> 确认开始生成

Agent 把这条消息与本版清单一起保存，开始生成工程和正式参数文件。

## 3. 打开交付文件，核对脚本与参数

为方便对话，把第一版交付编号记作 `web-r1`。收到回复后，先找到**模块化部署目录**和里面的 `terraform.tfvars`。下面是随包样例中这份文件的全部赋值。

```hcl
region          = "training-region"
existing_vpc_id = "11111111-2222-4333-8444-555555555555"

application_subnets = {
  web = {
    cidr       = "10.60.1.0/24"
    gateway_ip = "10.60.1.1"
  }
}
```

你可以追踪其中一个值。根模块将 `existing_vpc_id` 传给 `CreateSubnets`，子模块把它赋给新子网的 `vpc_id`。即使没写过 Terraform，也可以通过注释和这一行代码核对“web 究竟连到哪个 VPC”。[正式参数文件](../examples/confirmed-subnet/deployment/terraform.tfvars) · [根模块](../examples/confirmed-subnet/deployment/main.tf) · [创建子网的代码](../examples/confirmed-subnet/deployment/Modules/CreateSubnets/main.tf)

随包样例提供了可打开的部署代码、参数和批准记录。为你自己的项目生成工程时，Agent 还会给出与当次交付对应的报告、定位表和运行说明。可以按下表逐项查看。

| 收到的文件或结果 | 怎么用 |
| --- | --- |
| 部署目录中的 `.tf`、`Modules/` 和 `terraform.tfvars` | 给操作员的脚本和正式参数。先看版本、区域和参数，再看模块如何创建对象。 |
| `ARCHITECTURE.md` | 本版部署架构图。可以在交付回复中直接看，也可以在工程目录打开这份文件。[打开样例审核页](../examples/confirmed-subnet/deployment/ARCHITECTURE.md) |
| 离线保留的批准记录和参数检查结果 | 批准记录来自你的确认。Agent 用它检查正式文件，再沿代码核对最终使用这些值的资源。[本例的批准记录](../examples/confirmed-subnet/confirmed-inputs.json) |
| 离线验证工程和报告 | 报告列出静态检查及模拟测试通过数。模块化部署工程的参数、绑定和目标版本检查单独报告，尚待执行的检查也会列出。 |
| `DEPLOYMENT-MAP.md` 和 `OPERATIONS.md` | 前者把业务名、Terraform 地址和代码位置对上，后者告诉操作员如何人工执行，以及出错后带回哪些记录。 |

**想亲手验证一次？** 在安装好的 `hcs-terraform` 目录打开终端，按系统选一条。它直接读取教学工程，做这一步无需连接 HCS。

**Windows PowerShell**

```powershell
.\bin\windows_amd64\hcs-tf.exe inputs check --project .\examples\confirmed-subnet\deployment --confirmed .\examples\confirmed-subnet\confirmed-inputs.json --json
```

**Linux Shell**

```sh
./bin/linux_amd64/hcs-tf inputs check --project ./examples/confirmed-subnet/deployment --confirmed ./examples/confirmed-subnet/confirmed-inputs.json --json
```

本例的预期结果是 `status=passed`、`stage=inputs`、`checked=3`。三个根输入分别是区域、VPC ID 和包含 web 配置的子网集合。这个结果说明文件与批准值一致。模拟测试使用包内 Terraform 1.17.1 和 HCS Provider 2.4.29 检查模型。部署工程默认面向 Terraform 0.12.31，实际租户中的权限和网段占用情况由操作员在线核对。

在这份样例里，工具能算出网关属于 web 子网。你只提供了 VPC ID，所以结果还带有 `vpc_range_unknown`。可以让网络团队提供此 VPC 的可用网段再核对，也可以将这个现场核对项明确写进交付说明。如果把网关错填成 `10.60.2.1`，即使批准记录里也写了相同的值，工具仍会指出 web 网关越界，Agent 会当轮请你修正。[输入合理性检查](input-plausibility.md)

读报告时，先找它验证了哪份工程。扁平模型的结果应显示 `stage=test`、`status=passed`，且通过数等于预期数。再看模块化部署工程是否完成了目标版本的静态检查。如果交付说明写着“缺少 Terraform 0.12.31，目标版本静态检查待执行”，把这项交给具备对应环境的操作员，在审核计划前完成。

## 4. 看图审核这版工程

收到 `web-r1` 时，架构图已经随工程生成。Agent 会展示本版图，请你审核。例如：“请核对 web 是否接入了正确的 VPC，网段和网关是否符合预期？”你也可以从部署目录的 `ARCHITECTURE.md` 打开同一张图。

![教学环境中既有 VPC 和 web 子网的关系，以及每个对象的实际参数](../examples/confirmed-subnet/deployment/ARCHITECTURE.svg)

从 VPC 顺着线找到 `web`。看 VPC 是否标为复用、ID 是否与网络团队提供的一致，再核对 web 的网段和网关。新子网的 ID 要到部署后才会产生。你可以回复“我确认 web-r1 的图符合预期”，也可以指出节点和期望值。[打开完整 SVG](../examples/confirmed-subnet/deployment/ARCHITECTURE.svg) · [查看同一工程的 Mermaid 图](deployment-diagram.md#随包子网案例)

如果稍后才有时间审核，随时可以打开随这版工程保存的图。审核状态会保留为“待客户审核”。

如果你看图后说“web 要搬到另一个已有 VPC，再加一个 ops 子网”，Agent 会从第一步重新梳理需求，并把 web、ops 两个子网都列入新版范围。它会问目标 VPC 如何确定、ops 接入哪个 VPC、ops 的网段和网关用什么，并核对原来为 web 规划的地址能否沿用。你可以分次回答，每次都能看到还缺哪些信息。新版完整清单经你单独授权后，才会生成工程和新的审核图。

## 5. 把工程交给在线操作员

如果只是练习，到这里就完成了一次离线交付。真实项目中，你把批准的部署工程、交付编号、资源定位表和运行说明人工带到在线环境。操作员使用原生 Terraform、对应版本的 HCS Provider 和系统 Shell。

1. 按 `OPERATIONS.md` 核对交付编号、目标租户、工作区和版本，再初始化并做静态检查。
2. 生成本次计划，检查准备创建、修改或删除的对象。本例首次部署的预期是**新增一个 web 子网，复用既有 VPC**。若计划出现要创建另一个 VPC 或删除资源，停在计划审核这一步，把差异带回来。
3. 使用 `plan -detailed-exitcode` 时，退出码 0 表示无变更，2 表示有待审核的变更，1 表示失败。人工批准后执行本次保存的计划并记录结果。成功时，可在输出 `subnet_infos` 中按键 `web` 查新子网 ID。[样例输出定义](../examples/confirmed-subnet/deployment/outputs.tf) · [Windows 和 Linux 的人工执行步骤](online-feedback.md)

## 6. 如果执行失败，把能定位问题的信息带回来

假设操作员在 `apply` 阶段收到网段重叠的提示。下面是**模拟反馈**。用你实际看到的错误、交付编号和文件替换示例内容。

> 交付编号 web-r1，Linux，Terraform 0.12.31，HCS Provider 2.4.29。使用约定的工作区，未改交付文件。plan 退出 2，审核后执行，apply 退出 1，提示 web 子网的网段与现有子网重叠。附件是脱敏后的 execution.txt、version.log、plan.log 和 apply.log。请帮我定位是哪组参数，并告诉我需要网络团队确认什么。

保留原始错误码、时间、资源地址及行号，便于匹配版本和对象。上传前清除凭证、令牌和敏感业务值。状态文件、保存的计划文件和含真实值的 `tfvars` 留在在线环境。

Agent 会按资源地址 `module.CreateSubnets.hcs_vpc_subnet.application["web"]` 找回这版代码和已批准的网段。对于这个报错，操作员应先核对实际资源和状态，网络团队确认冲突范围及可分配的网段。离线 Agent 无法替他们判断哪个地址段空闲。

## 7. 确认改动，接收修订版

> 操作员已核对，本次没有创建 web 子网。网络团队确认可使用 `10.60.2.0/24`，网关为 `10.60.2.1`。我批准只改 web 的网段和网关，区域和 VPC 沿用 web-r1。请重新验证并交付。

Agent 会先从需求识别重新走一遍，确认 `web-r2` 仍只在原 VPC 中新建 web 子网，核对新网段和网关，再检查整版输入。它会回显完整清单，标出这两处变化。核对无误后，为这次修订单独发一条消息。

> 确认开始生成

收到 `web-r2` 后，打开随修订版交付的新图。找到 `web` 节点，核对网段已从 `10.60.1.0/24` 改为 `10.60.2.0/24`，网关已从 `10.60.1.1` 改为 `10.60.2.1`，连线仍指向原 VPC。你可以把图与新版 `terraform.tfvars` 并排审核。确认后，操作员针对 **web-r2 重新生成计划**并审核，按现场执行结果反馈。

如果这次在线执行成功，操作员可以回复“web-r2 的计划新增一个 web 子网，已审核并执行，apply 退出 0。已从输出中取得新子网 ID，并核对归属 VPC 和实际网段”。把这条现场反馈与 `web-r2` 一起留存，便于下一位同事查明最终部署的是哪一版。
