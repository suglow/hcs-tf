# 本部署使用客户目标版本及固定版本的 HCS Provider。
terraform {
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
  }
}
