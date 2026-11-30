mock_provider "hcs" {
  override_during = plan

  mock_resource "hcs_vpc" {
    defaults = {
      id = "11111111-1111-4111-8111-111111111111"
    }
  }
}

run "mock_subnet_plan" {
  command = plan

  assert {
    condition = (
      hcs_vpc_subnet.example.cidr == "10.42.1.0/24" &&
      hcs_vpc_subnet.example.gateway_ip == "10.42.1.1" &&
      hcs_vpc_subnet.example.vpc_id == "11111111-1111-4111-8111-111111111111"
    )
    error_message = "The subnet must retain its network settings and reference the mock VPC ID."
  }
}
