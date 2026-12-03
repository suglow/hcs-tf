# 教学租户：本次在已确认的区域中复用网络团队提供的 VPC。
region          = "training-region"
existing_vpc_id = "11111111-2222-4333-8444-555555555555"

# 业务键 web 用于定位应用子网；网关由客户明确指定。
application_subnets = {
  web = {
    cidr       = "10.60.1.0/24"
    gateway_ip = "10.60.1.1"
  }
}
