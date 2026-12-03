# 下游按与输入相同的业务键查找创建出的子网。
output "subnet_infos" {
  description = "以业务名称为键的子网信息，每项包含 HCS 子网 ID。"
  value       = { for key, subnet in hcs_vpc_subnet.application : key => { id = subnet.id } }
}
