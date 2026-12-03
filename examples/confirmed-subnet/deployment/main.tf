# 把确认的业务键和 VPC ID 原样传给子网模块。
module "CreateSubnets" {
  source = "./Modules/CreateSubnets"

  application_subnets = var.application_subnets
  existing_vpc_id     = var.existing_vpc_id
}
