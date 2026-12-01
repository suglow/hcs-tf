# 离线验证与修复

## 包定位、镜像与 Provider 锁

`hcs-tf` 优先使用显式 `--bundle`。省略时从可执行文件位置定位清单，发行版的包根位于 `bin/<platform>/` 上两级。运行时按操作系统和架构选择包内 Terraform 和 Provider ZIP，依据 `manifests/runtime.sha256` 校验后再执行。`doctor` 还会初始化临时工程并调用 `terraform providers schema -json`，以检验实际 Provider 加载与本机通信。[包定位](../cmd/hcs-tf/bundle_root.go) · [运行时检查](../cmd/hcs-tf/main.go)

CLI 在临时工作区写入 `terraform.rc`，用 `TF_CLI_CONFIG_FILE` 指定仅含 HCS 文件镜像的安装配置，并关闭 Terraform 更新检查。它以绝对路径启动包内 Terraform，仅继承必要的系统环境变量。Terraform 从镜像安装插件，并通过本机回环完成插件通信。生成器使用固定 HCS 版本及 Windows、Linux 两个 `h1` 校验值的规范锁。验证时复制工程自带的锁，缺失时使用包内规范锁，随后由 Terraform 以 `-lockfile=readonly` 初始化。[运行环境](../cmd/hcs-tf/runtime.go) · [Provider 锁](../cmd/hcs-tf/provider_lock.go)

## 分阶段验证

| 阶段 | 检查与证据 |
| --- | --- |
| `workspace`、`preflight` | 建立独立证据目录，解析本地扁平 HCS 工程及项目锁。对生成器使用的 Terraform 0.12 部署声明，仅在验证副本中替换版本和 Provider 来源声明，资源、变量及引用仍使用原文件的内容。测试必须在根目录或 `tests/`，每个测试文件都需要默认 HCS mock 和显式 `command = plan`。模块调用、其他 Provider、别名绑定、隐式 apply 和 tfvars 等超出当前支持范围。 |
| `integrity` | 核验固定运行时的 SHA256，配置本地镜像。 |
| `fmt`、`init` | 检查格式，按本地镜像初始化并关闭后端和交互输入。 |
| `validate`、`test` | 解析静态验证 JSON 和 Terraform Test 事件。成功须在 `test` 阶段完成且全部预期用例通过。 |

每次验证写入独立的 `report.json`，按阶段保存 stdout 和 stderr。报告关联 `run_id`、工具版本、平台、阶段状态、预期和通过数量及 Terraform 返回的诊断。退出码 0 表示通过，1 表示工程或断言失败，2 表示调用或运行环境故障。自动化读取 `status`、`stage` 和 `report` 来定位失败和保留原始证据。[预检实现](../cmd/hcs-tf/preflight.go) · [验证与报告](../cmd/hcs-tf/validate.go)

## 用确认意图约束修复

1. `repair init` 从客户独立确认的 spec 生成并验证确认工程，将 spec 和断言冻结到 `confirmed/`，把两者的 SHA256 写入 `session.json`。
2. `repair run` 先校验确认文件，再用候选 spec 生成工程。候选的 `type.logical_id` 地址集合必须与已确认集合一致。缺失或新增资源在 `spec` 阶段失败。
3. 资源集合通过后，用确认断言替换候选生成的测试，再跑完整验证。这样候选即使更改端口或改连 VPC，验收仍对照客户确认的端口和关系。

客户确认资源增删或地址变更后，用新的确认 spec 初始化新会话，原会话供追溯。

`session.json` 记录每轮候选、验证结果和指纹。诊断指纹忽略行号等位置变化，语义指纹忽略展示名、资源顺序和描述等非实质变化。资源类型、身份、属性、块和变量绑定参与语义比较。第二轮起，重复诊断且无实质变化会提前交接。其余工程失败最多进行三轮。已经记入轮次的运行环境故障通过 `runtime_failure` 交接。成功和终止都会产生 `handoff.json`。[修复实现](../cmd/hcs-tf/repair.go) · [轮次决策](../internal/repair/protocol.go)

## 并发与中断恢复

同一会话的修复执行由 `.repair.lock` 串行化。Windows 独占打开锁文件，Linux 使用非阻塞的独占 `flock`。锁随进程文件句柄释放。活动进程持锁时，另一次调用返回工作区错误。

会话记录以同目录临时文件写入后替换。若中断发生在 `session.json` 保存之前，解除故障后重跑会沿用未记录的轮次编号，在 `round-N-retry-*` 写入新尝试，保留原目录证据。若终态已保存而 `handoff.json` 写入失败，按协议用原输入重跑可恢复交接。故障排查以命令和会话记录中的实际 `project`、`spec` 和报告路径为准。[修复协议](../skill/references/repair-protocol.md)
