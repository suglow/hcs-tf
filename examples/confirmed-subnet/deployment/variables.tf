# 部署根模块接收客户逐项确认的网络参数。
variable "region" {
  description = "网络所在的 HCS 区域，由部署人员确认。"
  type        = string
}

variable "existing_vpc_id" {
  description = "网络团队提供的现有 VPC ID。"
  type        = string
}

variable "application_subnets" {
  description = "按业务名称配置应用子网，每项包括已确认的 CIDR 和网关。"
  type = map(object({
    cidr       = string
    gateway_ip = string
  }))
}
