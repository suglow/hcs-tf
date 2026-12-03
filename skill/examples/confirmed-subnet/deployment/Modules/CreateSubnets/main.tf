# 仅在既有 VPC 内创建客户确认的子网。
resource "hcs_vpc_subnet" "application" {
  # 业务键决定资源地址和下游查找键，更名会改变该地址。
  for_each = var.application_subnets

  name       = each.key
  vpc_id     = var.existing_vpc_id
  cidr       = each.value.cidr
  gateway_ip = each.value.gateway_ip
}
