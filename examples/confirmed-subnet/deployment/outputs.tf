# 把新子网交给需要使用它的部署人员。
output "subnet_infos" {
  description = "按业务名称索引的子网信息，包含新建子网的 ID。"
  value       = module.CreateSubnets.subnet_infos
}
