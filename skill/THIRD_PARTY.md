# Licenses for bundled components

Paths below are relative to the extracted Skill package.

The original `hcs-tf` CLI, Skill documentation and examples are covered by the [project MIT license](LICENSE). The bundled components have the terms listed below.

## Terraform CLI 1.17.1

The bundled Terraform executable is distributed under IBM's Business Source License 1.1, including its Additional Use Grant. The complete license is `terraform-windows_amd64-LICENSE.txt` or `terraform-linux_amd64-LICENSE.txt` in [bundle/licenses](bundle/licenses/). [Terraform 1.17.1 license and Additional Use Grant](https://github.com/hashicorp/terraform/blob/v1.17.1/LICENSE)

## HCS Provider 2.4.29

The HCS Provider is distributed under the Mozilla Public License 2.0. The package includes the [Provider license](bundle/licenses/hcs-LICENSE) and the [corresponding source archive](bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz). Extract the source archive with `tar -xzf terraform-provider-hcs-2.4.29.tar.gz`. The embedded Huawei Cloud SDK license is included in that source archive and in the [separate SDK license file](bundle/licenses/hcs-sdk-APACHE-LICENSE.txt). [HCS Provider 2.4.29 release](https://github.com/huaweicloud/terraform-provider-hcs/releases/tag/v2.4.29)

## Linked libraries and notices

See the [component inventory and notices](bundle/licenses/third-party/THIRD_PARTY_NOTICES.md), [SPDX software bill of materials](bundle/licenses/third-party/sbom.json), and [upstream source information](bundle/licenses/third-party/UPSTREAM_SOURCES.md). The inventory links each component to its packaged license and attribution files.
