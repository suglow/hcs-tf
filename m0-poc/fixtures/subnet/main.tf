terraform {
  required_version = "= 1.17.1"

  required_providers {
    hcs = {
      source  = "huaweicloud/hcs"
      version = "= 2.4.29"
    }
  }
}

resource "hcs_vpc" "example" {
  name = "m0-vpc"
  cidr = "10.42.0.0/16"
}

resource "hcs_vpc_subnet" "example" {
  name       = "m0-subnet"
  cidr       = "10.42.1.0/24"
  gateway_ip = "10.42.1.1"
  vpc_id     = hcs_vpc.example.id
}
