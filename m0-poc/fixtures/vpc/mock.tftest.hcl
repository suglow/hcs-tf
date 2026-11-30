mock_provider "hcs" {
  override_during = plan

  mock_resource "hcs_vpc" {
    defaults = {
      id = "11111111-1111-4111-8111-111111111111"
    }
  }
}

run "mock_vpc_plan" {
  command = plan

  assert {
    condition = (
      hcs_vpc.example.name == "m0-vpc" &&
      hcs_vpc.example.cidr == "10.42.0.0/16" &&
      hcs_vpc.example.id == "11111111-1111-4111-8111-111111111111"
    )
    error_message = "The plan must preserve the configured VPC and use the mock VPC ID."
  }
}
