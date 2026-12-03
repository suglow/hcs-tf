# 子模块继承根模块的 HCS 配置，并声明相同的版本要求。
terraform {
  required_version = "~> 0.12.31"

  required_providers {
    hcs = "= 2.4.29"
  }
}
