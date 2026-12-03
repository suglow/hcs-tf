# 从根模块接收已确认的 VPC 和子网参数。
variable "existing_vpc_id" {
  description = "根模块传入的既有 VPC ID，用于确定新子网的归属。"
  type        = string
}

variable "application_subnets" {
  description = "由根模块按业务名称索引的子网配置，含 CIDR 和网关 IP。"
  type = map(object({
    cidr       = string
    gateway_ip = string
  }))
}
