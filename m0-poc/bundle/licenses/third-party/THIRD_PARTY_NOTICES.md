# Third-party notices for HCS Terraform Skill

This inventory covers the `hcs-tf` CLI, Terraform 1.17.1, and HCS Provider 2.4.29 binaries for Linux AMD64 and Windows AMD64. The machine-readable companion is [`sbom.json`](sbom.json).

The audit-derived license expression represents the union of license notices found for all linked packages of a module. `AND` is used where more than one license applies to different linked portions. `NOASSERTION` marks original `hcs-tf` source for which the distributor must select a project license before external publication.

## Primary components

| Component | Version | Declared license | Review note |
| --- | --- | --- | --- |
| Terraform | 1.17.1 | BUSL-1.1 AND BSD-3-Clause AND MPL-2.0 | Official binaries and checksum/signature evidence are included. Production use remains subject to the upstream BUSL terms. |
| HCS Provider and embedded SDK | 2.4.29 | MPL-2.0 AND Apache-2.0 | The unmodified corresponding source archive and the embedded SDK license are included. |
| hcs-tf CLI | release-defined | NOASSERTION | The distributor must select and add the project license before external publication. |
| Go standard library | go1.26.10 and go1.27.4 | BSD-3-Clause | License and patent grant text are included. |

## Linked Go modules

| Component | Version | Declared license | Consumed by | License evidence |
| --- | --- | --- | --- | --- |
| cel.dev/expr | v0.25.2 | Apache-2.0 | terraform | `components/cel.dev_expr-65748cca63/001-LICENSE` |
| cloud.google.com/go | v0.123.0 | Apache-2.0 | terraform | `components/cloud.google.com_go-be3265ee00/001-LICENSE`<br>`components/cloud.google.com_go-be3265ee00/002-LICENSE` |
| cloud.google.com/go/auth | v0.18.2 | Apache-2.0 | terraform | `components/cloud.google.com_go_auth-b7824aefe9/001-LICENSE` |
| cloud.google.com/go/auth/oauth2adapt | v0.2.8 | Apache-2.0 | terraform | `components/cloud.google.com_go_auth_oauth2adapt-a6652874e6/001-LICENSE` |
| cloud.google.com/go/compute/metadata | v0.9.0 | Apache-2.0 | terraform | `components/cloud.google.com_go_compute_metadata-7e64d54f7c/001-LICENSE` |
| cloud.google.com/go/iam | v1.5.3 | Apache-2.0 | terraform | `components/cloud.google.com_go_iam-412a7ef85f/001-LICENSE` |
| cloud.google.com/go/monitoring | v1.24.3 | Apache-2.0 | terraform | `components/cloud.google.com_go_monitoring-bbb669d985/001-LICENSE` |
| cloud.google.com/go/storage | v1.61.3 | Apache-2.0 | terraform | `components/cloud.google.com_go_storage-2e990b2306/001-LICENSE` |
| dario.cat/mergo | v1.0.1 | BSD-3-Clause | terraform | `components/dario.cat_mergo-8bf4337464/001-LICENSE` |
| github.com/agext/levenshtein | v1.2.1 | Apache-2.0 | cli | `components/github.com_agext_levenshtein-b531d4dcbf/001-LICENSE`<br>`components/github.com_agext_levenshtein-b531d4dcbf/002-NOTICE` |
| github.com/agext/levenshtein | v1.2.2 | Apache-2.0 | provider | `components/github.com_agext_levenshtein-5d36fcaffd/001-LICENSE`<br>`components/github.com_agext_levenshtein-5d36fcaffd/002-NOTICE` |
| github.com/agext/levenshtein | v1.2.3 | Apache-2.0 | terraform | `components/github.com_agext_levenshtein-bf31150a50/001-LICENSE`<br>`components/github.com_agext_levenshtein-bf31150a50/002-NOTICE` |
| github.com/aliyun/alibaba-cloud-sdk-go | v1.61.1501 | Apache-2.0 | terraform | `components/github.com_aliyun_alibaba-cloud-sdk-go-0111193789/001-LICENSE` |
| github.com/aliyun/aliyun-oss-go-sdk | v2.2.7+incompatible | MIT | terraform | `components/github.com_aliyun_aliyun-oss-go-sdk-45aecc570c/001-LICENSE` |
| github.com/aliyun/aliyun-tablestore-go-sdk | v4.1.2+incompatible | Apache-2.0 | terraform | `components/github.com_aliyun_aliyun-tablestore-go-sdk-cbe65296f3/001-LICENSE` |
| github.com/apparentlymart/go-cidr | v1.1.0 | MIT | terraform | `components/github.com_apparentlymart_go-cidr-33f93b7f54/001-LICENSE` |
| github.com/apparentlymart/go-shquot | v0.0.1 | MIT | terraform | `components/github.com_apparentlymart_go-shquot-cbe9c2804c/001-LICENSE` |
| github.com/apparentlymart/go-textseg/v13 | v13.0.0 | MIT | provider | `components/github.com_apparentlymart_go-textseg_v13-4aba074537/001-LICENSE` |
| github.com/apparentlymart/go-textseg/v15 | v15.0.0 | MIT | cli, terraform | `components/github.com_apparentlymart_go-textseg_v15-58b8e1598f/001-LICENSE` |
| github.com/apparentlymart/go-userdirs | v0.0.0-20200915174352-b0c018a67c13 | MIT | terraform | `components/github.com_apparentlymart_go-userdirs-289b290ab4/001-LICENSE` |
| github.com/apparentlymart/go-versions | v1.0.2 | MIT | terraform | `components/github.com_apparentlymart_go-versions-9b9e6fd11f/001-LICENSE` |
| github.com/armon/circbuf | v0.0.0-20190214190532-5111143e8da2 | MIT | terraform | `components/github.com_armon_circbuf-1ff35ddb81/001-LICENSE` |
| github.com/armon/go-metrics | v0.4.1 | MIT | terraform | `components/github.com_armon_go-metrics-44a970bfd3/001-LICENSE` |
| github.com/armon/go-radix | v1.0.0 | MIT | terraform | `components/github.com_armon_go-radix-3c9001ff1c/001-LICENSE` |
| github.com/aws/aws-sdk-go-v2 | v1.41.5 | Apache-2.0 AND BSD-3-Clause | terraform | `components/github.com_aws_aws-sdk-go-v2-2ac857ffd7/001-LICENSE`<br>`components/github.com_aws_aws-sdk-go-v2-2ac857ffd7/002-LICENSE.txt`<br>`components/github.com_aws_aws-sdk-go-v2-2ac857ffd7/003-NOTICE.txt` |
| github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream | v1.7.8 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_aws_protocol_eventstream-7bd092a68a/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/config | v1.32.12 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_config-756f74c1a1/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/credentials | v1.19.12 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_credentials-15fcc57644/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/feature/ec2/imds | v1.18.20 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_feature_ec2_imds-954f23d6b4/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/feature/s3/manager | v1.17.22 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_feature_s3_manager-6ef466b584/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/configsources | v1.4.21 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_internal_configsources-3eeffda02a/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 | v2.7.21 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_internal_endpoints_v2-d5617f4388/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/ini | v1.8.6 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_internal_ini-1c29190786/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/internal/v4a | v1.4.22 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_internal_v4a-2c8874ea5b/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/dynamodb | v1.56.2 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_dynamodb-019cc63ea1/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/iam | v1.53.6 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_iam-7b4f589a0f/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding | v1.13.7 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_internal_accept-encoding-f91767e1e8/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/checksum | v1.9.13 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_internal_checksum-5efb8299a3/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery | v1.11.20 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_internal_endpoint-discovery-ebf13e75fc/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/presigned-url | v1.13.21 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_internal_presigned-url-57f4b6dff5/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/internal/s3shared | v1.19.21 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_internal_s3shared-b33c147919/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/s3 | v1.97.3 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_s3-97b7d7f4b8/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/signin | v1.0.8 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_signin-c8c4eccfb0/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sns | v1.39.13 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_sns-778f80f2f0/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sqs | v1.42.24 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_sqs-95f3b86f19/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sso | v1.30.13 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_sso-9cdd2af8f7/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/ssooidc | v1.35.17 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_ssooidc-ff284cce55/001-LICENSE.txt` |
| github.com/aws/aws-sdk-go-v2/service/sts | v1.41.9 | Apache-2.0 | terraform | `components/github.com_aws_aws-sdk-go-v2_service_sts-de9b1e47c5/001-LICENSE.txt` |
| github.com/aws/smithy-go | v1.24.2 | Apache-2.0 AND BSD-3-Clause | terraform | `components/github.com_aws_smithy-go-5828f77c29/001-LICENSE`<br>`components/github.com_aws_smithy-go-5828f77c29/002-LICENSE`<br>`components/github.com_aws_smithy-go-5828f77c29/003-NOTICE` |
| github.com/Azure/go-ntlmssp | v0.1.1 | MIT | terraform | `components/github.com_Azure_go-ntlmssp-81d61ce67c/001-LICENSE` |
| github.com/beorn7/perks | v1.0.1 | MIT | terraform | `components/github.com_beorn7_perks-6a4a306d3a/001-LICENSE` |
| github.com/bgentry/go-netrc | v0.0.0-20140422174119-9fd32a8b3d3d | MIT | terraform | `components/github.com_bgentry_go-netrc-3a63a4ae15/001-LICENSE` |
| github.com/bgentry/speakeasy | v0.1.0 | MIT | terraform | `components/github.com_bgentry_speakeasy-eda174f9c3/001-LICENSE`<br>`components/github.com_bgentry_speakeasy-eda174f9c3/002-LICENSE_WINDOWS` |
| github.com/bmatcuk/doublestar | v1.1.5 | MIT | terraform | `components/github.com_bmatcuk_doublestar-c3407d76f2/001-LICENSE` |
| github.com/cenkalti/backoff/v5 | v5.0.3 | MIT | terraform | `components/github.com_cenkalti_backoff_v5-a96cd76420/001-LICENSE` |
| github.com/cespare/xxhash/v2 | v2.3.0 | MIT | terraform | `components/github.com_cespare_xxhash_v2-fe2c5c159c/001-LICENSE.txt` |
| github.com/chnsz/golangsdk | v1.58.2 | Apache-2.0 | provider | `components/github.com_chnsz_golangsdk-eed8f70078/001-LICENSE` |
| github.com/ChrisTrenkamp/goxpath | v0.0.0-20190607011252-c5096ec8773d | MIT | terraform | `components/github.com_ChrisTrenkamp_goxpath-09d1a74ba9/001-LICENSE` |
| github.com/chzyer/readline | v0.0.0-20180603132655-2972be24d48e | MIT | terraform | `components/github.com_chzyer_readline-4eb304d4f0/001-LICENSE` |
| github.com/clbanning/mxj | v1.8.4 | MIT | terraform | `components/github.com_clbanning_mxj-b08f80d356/001-LICENSE`<br>`components/github.com_clbanning_mxj-b08f80d356/002-LICENSE` |
| github.com/cloudflare/circl | v1.6.3 | BSD-3-Clause | terraform | `components/github.com_cloudflare_circl-62b7b6f430/001-LICENSE`<br>`components/github.com_cloudflare_circl-62b7b6f430/002-LICENSE` |
| github.com/cncf/xds/go | v0.0.0-20260202195803-dba9d589def2 | Apache-2.0 | terraform | `components/github.com_cncf_xds_go-6bf5f7cf59/001-LICENSE` |
| github.com/davecgh/go-spew | v1.1.1 | ISC | provider | `components/github.com_davecgh_go-spew-28f11a96bd/001-LICENSE` |
| github.com/davecgh/go-spew | v1.1.2-0.20180830191138-d8f796af33cc | ISC | terraform | `components/github.com_davecgh_go-spew-565d6be461/001-LICENSE` |
| github.com/dylanmei/iso8601 | v0.1.0 | MIT | terraform | `components/github.com_dylanmei_iso8601-52407b7383/001-LICENSE` |
| github.com/emicklei/go-restful/v3 | v3.11.0 | MIT | terraform | `components/github.com_emicklei_go-restful_v3-7a63235137/001-LICENSE` |
| github.com/envoyproxy/go-control-plane/envoy | v1.37.0 | Apache-2.0 | terraform | `components/github.com_envoyproxy_go-control-plane_envoy-d6cb4246ad/001-LICENSE` |
| github.com/envoyproxy/protoc-gen-validate | v1.3.3 | Apache-2.0 | terraform | `components/github.com_envoyproxy_protoc-gen-validate-e44303d3e0/001-LICENSE` |
| github.com/fatih/color | v1.13.0 | MIT | provider | `components/github.com_fatih_color-0eee2a267e/001-LICENSE.md` |
| github.com/fatih/color | v1.18.0 | MIT | terraform | `components/github.com_fatih_color-e8deca80e3/001-LICENSE.md` |
| github.com/felixge/httpsnoop | v1.0.4 | MIT | terraform | `components/github.com_felixge_httpsnoop-0383f88df4/001-LICENSE.txt` |
| github.com/fxamacker/cbor/v2 | v2.7.0 | MIT | terraform | `components/github.com_fxamacker_cbor_v2-5bc4c569ac/001-LICENSE` |
| github.com/GehirnInc/crypt | v0.0.0-20200316065508-bb7000b8a962 | BSD-2-Clause | provider | `components/github.com_GehirnInc_crypt-7e706e6bfa/001-LICENSE` |
| github.com/go-jose/go-jose/v4 | v4.1.6 | Apache-2.0 AND BSD-3-Clause | terraform | `components/github.com_go-jose_go-jose_v4-55cb2a19f7/001-LICENSE`<br>`components/github.com_go-jose_go-jose_v4-55cb2a19f7/002-LICENSE` |
| github.com/go-logr/logr | v1.4.4 | Apache-2.0 | terraform | `components/github.com_go-logr_logr-75fd2ba99c/001-LICENSE` |
| github.com/go-logr/stdr | v1.2.2 | Apache-2.0 | terraform | `components/github.com_go-logr_stdr-e037074f96/001-LICENSE` |
| github.com/go-openapi/jsonpointer | v0.21.0 | Apache-2.0 | terraform | `components/github.com_go-openapi_jsonpointer-cb801f0cd9/001-LICENSE` |
| github.com/go-openapi/jsonreference | v0.20.2 | Apache-2.0 | terraform | `components/github.com_go-openapi_jsonreference-7dde7057c3/001-LICENSE` |
| github.com/go-openapi/swag | v0.23.0 | Apache-2.0 | terraform | `components/github.com_go-openapi_swag-b9236676f1/001-LICENSE` |
| github.com/gofrs/flock | v0.10.0 | BSD-3-Clause | terraform | `components/github.com_gofrs_flock-5cf23aa7de/001-LICENSE` |
| github.com/gofrs/uuid | v4.0.0+incompatible | MIT | terraform | `components/github.com_gofrs_uuid-411075dd2b/001-LICENSE` |
| github.com/gogo/protobuf | v1.3.2 | BSD-3-Clause | terraform | `components/github.com_gogo_protobuf-fd89cddb35/001-LICENSE` |
| github.com/golang/protobuf | v1.5.3 | BSD-3-Clause | provider | `components/github.com_golang_protobuf-4fa5b55367/001-LICENSE` |
| github.com/golang/protobuf | v1.5.4 | BSD-3-Clause | terraform | `components/github.com_golang_protobuf-0cbd69f3c7/001-LICENSE` |
| github.com/google/gnostic-models | v0.6.9 | Apache-2.0 | terraform | `components/github.com_google_gnostic-models-679e800f80/001-LICENSE` |
| github.com/google/go-cmp | v0.5.9 | BSD-3-Clause | provider | `components/github.com_google_go-cmp-d4d954fb87/001-LICENSE` |
| github.com/google/go-cmp | v0.6.0 | BSD-3-Clause | cli | `components/github.com_google_go-cmp-69606365d2/001-LICENSE` |
| github.com/google/go-cmp | v0.7.0 | BSD-3-Clause | terraform | `components/github.com_google_go-cmp-68154086d1/001-LICENSE` |
| github.com/google/go-querystring | v1.2.0 | BSD-3-Clause | terraform | `components/github.com_google_go-querystring-02910f21f8/001-LICENSE` |
| github.com/google/s2a-go | v0.1.9 | Apache-2.0 | terraform | `components/github.com_google_s2a-go-887d07c246/001-LICENSE.md` |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause | terraform | `components/github.com_google_uuid-d0d666767b/001-LICENSE` |
| github.com/googleapis/enterprise-certificate-proxy | v0.3.14 | Apache-2.0 | terraform | `components/github.com_googleapis_enterprise-certificate-proxy-e612dc7d85/001-LICENSE` |
| github.com/googleapis/gax-go/v2 | v2.17.0 | BSD-3-Clause | terraform | `components/github.com_googleapis_gax-go_v2-664c7277c3/001-LICENSE` |
| github.com/GoogleCloudPlatform/opentelemetry-operations-go/detectors/gcp | v1.33.0 | Apache-2.0 | terraform | `components/github.com_GoogleCloudPlatform_opentelemetry-operations-go_detectors_gcp-b0bf10bb9c/001-LICENSE` |
| github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/metric | v0.55.0 | Apache-2.0 | terraform | `components/github.com_GoogleCloudPlatform_opentelemetry-operations-go_exporter_metr-8d7e6fa420/001-LICENSE` |
| github.com/GoogleCloudPlatform/opentelemetry-operations-go/internal/resourcemapping | v0.55.0 | Apache-2.0 | terraform | `components/github.com_GoogleCloudPlatform_opentelemetry-operations-go_internal_reso-aeecc1f0a3/001-LICENSE` |
| github.com/grpc-ecosystem/grpc-gateway/v2 | v2.29.0 | BSD-3-Clause | terraform | `components/github.com_grpc-ecosystem_grpc-gateway_v2-500286833e/001-LICENSE.md`<br>`components/github.com_grpc-ecosystem_grpc-gateway_v2-500286833e/002-LICENSE` |
| github.com/hashicorp/aws-sdk-go-base/v2 | v2.0.0-beta.72 | MPL-2.0 | terraform | `components/github.com_hashicorp_aws-sdk-go-base_v2-cb50f37345/001-LICENSE` |
| github.com/hashicorp/cli | v1.1.7 | MPL-2.0 | terraform | `components/github.com_hashicorp_cli-899c2bf8bf/001-LICENSE` |
| github.com/hashicorp/consul/api | v1.32.1 | MPL-2.0 | terraform | `components/github.com_hashicorp_consul_api-950438f00b/001-LICENSE` |
| github.com/hashicorp/errwrap | v1.1.0 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_errwrap-fea4f57a47/001-LICENSE` |
| github.com/hashicorp/go-azure-helpers | v0.72.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-azure-helpers-7a771ab5b5/001-LICENSE` |
| github.com/hashicorp/go-azure-sdk/resource-manager | v0.20250131.1134653 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-azure-sdk_resource-manager-5c1621dcd2/001-LICENSE` |
| github.com/hashicorp/go-azure-sdk/sdk | v0.20250131.1134653 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-azure-sdk_sdk-4cb9bf11f7/001-LICENSE` |
| github.com/hashicorp/go-checkpoint | v0.5.0 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_go-checkpoint-ac9e14dd4f/001-LICENSE` |
| github.com/hashicorp/go-cleanhttp | v0.5.2 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_go-cleanhttp-71cdee800e/001-LICENSE` |
| github.com/hashicorp/go-cty | v1.4.1 | MIT | terraform | `components/github.com_hashicorp_go-cty-882aef949e/001-LICENSE` |
| github.com/hashicorp/go-cty | v1.4.1-0.20200414143053-d3edf31b6320 | MIT | provider | `components/github.com_hashicorp_go-cty-0807a10d13/001-LICENSE` |
| github.com/hashicorp/go-getter | v1.8.6 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-getter-be06437aa5/001-LICENSE` |
| github.com/hashicorp/go-hclog | v1.2.1 | MIT | provider | `components/github.com_hashicorp_go-hclog-4e12e4f149/001-LICENSE` |
| github.com/hashicorp/go-hclog | v1.6.3 | MIT | terraform | `components/github.com_hashicorp_go-hclog-6238e58f1b/001-LICENSE` |
| github.com/hashicorp/go-immutable-radix | v1.3.1 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-immutable-radix-aba9fa9f33/001-LICENSE` |
| github.com/hashicorp/go-metrics | v0.5.4 | MIT | terraform | `components/github.com_hashicorp_go-metrics-7206313816/001-LICENSE` |
| github.com/hashicorp/go-multierror | v1.1.1 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_go-multierror-51a0f1d787/001-LICENSE` |
| github.com/hashicorp/go-plugin | v1.4.4 | MPL-2.0 | provider | `components/github.com_hashicorp_go-plugin-0779af2753/001-LICENSE` |
| github.com/hashicorp/go-plugin | v1.7.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-plugin-db9cf9d681/001-LICENSE` |
| github.com/hashicorp/go-retryablehttp | v0.7.8 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-retryablehttp-e18bd21a58/001-LICENSE` |
| github.com/hashicorp/go-rootcerts | v1.0.2 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-rootcerts-962ad3ed32/001-LICENSE` |
| github.com/hashicorp/go-slug | v0.18.3 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-slug-5cc218947e/001-LICENSE` |
| github.com/hashicorp/go-tfe | v1.112.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-tfe-f4b04c25be/001-LICENSE` |
| github.com/hashicorp/go-tfe/v2 | v2.6.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-tfe_v2-c7c8cec5d1/001-LICENSE` |
| github.com/hashicorp/go-uuid | v1.0.3 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_go-uuid-92a3fe458e/001-LICENSE` |
| github.com/hashicorp/go-version | v1.6.0 | MPL-2.0 | provider | `components/github.com_hashicorp_go-version-c75888134c/001-LICENSE` |
| github.com/hashicorp/go-version | v1.9.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_go-version-61a9292af2/001-LICENSE` |
| github.com/hashicorp/golang-lru | v1.0.2 | MPL-2.0 | terraform | `components/github.com_hashicorp_golang-lru-0b7902f318/001-LICENSE` |
| github.com/hashicorp/hc-install | v0.4.0 | MPL-2.0 | provider | `components/github.com_hashicorp_hc-install-a4df603a38/001-LICENSE` |
| github.com/hashicorp/hcl | v1.0.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_hcl-754e9a1f83/001-LICENSE` |
| github.com/hashicorp/hcl/v2 | v2.14.1 | MPL-2.0 | provider | `components/github.com_hashicorp_hcl_v2-7a4568cbf6/001-LICENSE` |
| github.com/hashicorp/hcl/v2 | v2.24.0 | MPL-2.0 | cli, terraform | `components/github.com_hashicorp_hcl_v2-d3b0fec690/001-LICENSE` |
| github.com/hashicorp/jsonapi | v1.4.3-0.20250220162346-81a76b606f3e | MIT | terraform | `components/github.com_hashicorp_jsonapi-2a536163be/001-LICENSE` |
| github.com/hashicorp/logutils | v1.0.0 | MPL-2.0 | provider, terraform | `components/github.com_hashicorp_logutils-1bad7883b7/001-LICENSE` |
| github.com/hashicorp/serf | v0.10.2 | MPL-2.0 | terraform | `components/github.com_hashicorp_serf-43e085a531/001-LICENSE`<br>`components/github.com_hashicorp_serf-43e085a531/002-copyright` |
| github.com/hashicorp/terraform | 1.17.1 | BSD-3-Clause AND BUSL-1.1 AND MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-f11d6d854c/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform-exec | v0.17.3 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-exec-d42dcf6d87/001-LICENSE` |
| github.com/hashicorp/terraform-json | v0.14.0 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-json-1be54fb264/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-go | v0.14.0 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-plugin-go-dbcb5f3c6c/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-go | v0.26.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-plugin-go-77b4962e26/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-log | v0.10.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-plugin-log-b64dda5f9c/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-log | v0.7.0 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-plugin-log-42bf9a5147/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-sdk/v2 | v2.24.0 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-plugin-sdk_v2-edf2879584/001-LICENSE` |
| github.com/hashicorp/terraform-plugin-sdk/v2 | v2.36.1 | MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-plugin-sdk_v2-a8225b19ac/001-LICENSE` |
| github.com/hashicorp/terraform-registry-address | v0.0.0-20220623143253-7d51757b572c | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-registry-address-a94280ad2f/001-LICENSE` |
| github.com/hashicorp/terraform-registry-address | v0.5.0 | MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-registry-address-aeb6380668/001-LICENSE` |
| github.com/hashicorp/terraform-svchost | v0.0.0-20200729002733-f050f53b9734 | MPL-2.0 | provider | `components/github.com_hashicorp_terraform-svchost-8b18216fe9/001-LICENSE` |
| github.com/hashicorp/terraform-svchost | v0.2.1 | MPL-2.0 | terraform | `components/github.com_hashicorp_terraform-svchost-93a730287f/001-LICENSE` |
| github.com/hashicorp/terraform/internal/backend/remote-state/azure | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_azure-8a573748fd/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/consul | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_consul-5bb1e0f4ae/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/cos | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_cos-1422c6e69d/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/gcs | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_gcs-9dcb967509/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/kubernetes | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_kubernetes-dfe35a3d9a/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/oci | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_oci-6084507f20/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/oss | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_oss-1dab605f75/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/pg | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_pg-3a2206d27f/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/backend/remote-state/s3 | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_backend_remote-state_s3-df329dc277/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/terraform/internal/legacy | v0.0.0-00010101000000-000000000000 | BUSL-1.1 | terraform | `components/github.com_hashicorp_terraform_internal_legacy-8153dd3a4c/license-terraform-linux_amd64-LICENSE.txt` |
| github.com/hashicorp/yamux | v0.0.0-20181012175058-2f1d1f20f75d | MPL-2.0 | provider | `components/github.com_hashicorp_yamux-84e56c1f87/001-LICENSE` |
| github.com/hashicorp/yamux | v0.1.2 | MPL-2.0 | terraform | `components/github.com_hashicorp_yamux-f08281d9ff/001-LICENSE` |
| github.com/huandu/xstrings | v1.5.0 | MIT | terraform | `components/github.com_huandu_xstrings-f2dc5e4f29/001-LICENSE` |
| github.com/huaweicloud/huaweicloud-sdk-go-v3 | v0.1.62 | BSD-2-Clause | provider | `components/github.com_huaweicloud_huaweicloud-sdk-go-v3-2c15fb3b48/001-LICENSE` |
| github.com/huaweicloud/terraform-provider-hcs | 2.4.29 | MPL-2.0 | provider | `components/github.com_huaweicloud_terraform-provider-hcs-5c75fd5f2c/license-hcs-LICENSE` |
| github.com/huaweicloud/terraform-provider-hcs/huaweicloudstack/sdk/huaweicloud | 2.4.29 | Apache-2.0 | provider | `components/github.com_huaweicloud_terraform-provider-hcs_huaweicloudstack_sdk_huawe-c210ef38e2/license-hcs-sdk-APACHE-LICENSE.txt` |
| github.com/huaweicloud/terraform-provider-huaweicloud | v1.58.1-0.20231213085948-51169dadfcdb | MPL-2.0 | provider | `components/github.com_huaweicloud_terraform-provider-huaweicloud-6cc6cc4c41/001-LICENSE` |
| github.com/jackofallops/giovanni | v0.28.0 | Apache-2.0 | terraform | `components/github.com_jackofallops_giovanni-a55b2f1c78/001-LICENSE` |
| github.com/jen20/awspolicyequivalence | v1.1.0 | MPL-2.0 | provider | `components/github.com_jen20_awspolicyequivalence-f4c97e1cb5/001-LICENSE` |
| github.com/jmespath/go-jmespath | v0.4.0 | Apache-2.0 | provider, terraform | `components/github.com_jmespath_go-jmespath-ffd1f0c018/001-LICENSE` |
| github.com/josharian/intern | v1.0.0 | MIT | terraform | `components/github.com_josharian_intern-7ac3da705f/001-license.md` |
| github.com/json-iterator/go | v1.1.12 | MIT | provider, terraform | `components/github.com_json-iterator_go-53f3286eb1/001-LICENSE` |
| github.com/kardianos/osext | v0.0.0-20190222173326-2bc1f35cddc0 | BSD-3-Clause | terraform | `components/github.com_kardianos_osext-f73e711f2b/001-LICENSE` |
| github.com/klauspost/compress | v1.19.1 | Apache-2.0 AND BSD-3-Clause AND MIT | terraform | `components/github.com_klauspost_compress-5e4c6b2d98/001-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/002-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/003-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/004-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/005-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/006-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/007-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/008-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/009-LICENSE`<br>`components/github.com_klauspost_compress-5e4c6b2d98/010-LICENSE.txt` |
| github.com/lib/pq | v1.10.3 | MIT | terraform | `components/github.com_lib_pq-f19368567f/001-LICENSE.md` |
| github.com/mailru/easyjson | v0.7.7 | MIT | terraform | `components/github.com_mailru_easyjson-d92f3fa04c/001-LICENSE` |
| github.com/Masterminds/goutils | v1.1.1 | Apache-2.0 | terraform | `components/github.com_Masterminds_goutils-22166ec6ea/001-LICENSE.txt` |
| github.com/Masterminds/semver/v3 | v3.3.0 | MIT | terraform | `components/github.com_Masterminds_semver_v3-cfa5a62deb/001-LICENSE.txt` |
| github.com/Masterminds/sprig/v3 | v3.3.0 | MIT | terraform | `components/github.com_Masterminds_sprig_v3-d78ff9d9b9/001-LICENSE.txt` |
| github.com/masterzen/simplexml | v0.0.0-20190410153822-31eea3082786 | Apache-2.0 | terraform | `components/github.com_masterzen_simplexml-bf952c410d/001-LICENSE` |
| github.com/masterzen/winrm | v0.0.0-20200615185753-c42b5136ff88 | Apache-2.0 | terraform | `components/github.com_masterzen_winrm-6dade3551a/001-LICENSE` |
| github.com/mattn/go-colorable | v0.1.12 | MIT | provider | `components/github.com_mattn_go-colorable-1268a91376/001-LICENSE` |
| github.com/mattn/go-colorable | v0.1.14 | MIT | terraform | `components/github.com_mattn_go-colorable-541d0d6363/001-LICENSE` |
| github.com/mattn/go-isatty | v0.0.14 | MIT | provider | `components/github.com_mattn_go-isatty-fcfeca873f/001-LICENSE` |
| github.com/mattn/go-isatty | v0.0.21 | MIT | terraform | `components/github.com_mattn_go-isatty-6a74d24226/001-LICENSE` |
| github.com/mattn/go-shellwords | v1.0.12 | MIT | terraform | `components/github.com_mattn_go-shellwords-e7bb862168/001-LICENSE` |
| github.com/Microsoft/go-winio | v0.6.2 | MIT | terraform | `components/github.com_Microsoft_go-winio-bcf6e0cff0/001-LICENSE` |
| github.com/microsoft/kiota-abstractions-go | v1.9.4 | MIT | terraform | `components/github.com_microsoft_kiota-abstractions-go-5a28da2a37/001-LICENSE` |
| github.com/microsoft/kiota-http-go | v1.5.6 | MIT | terraform | `components/github.com_microsoft_kiota-http-go-30aa10ce5a/001-LICENSE` |
| github.com/microsoft/kiota-serialization-form-go | v1.1.3 | MIT | terraform | `components/github.com_microsoft_kiota-serialization-form-go-fea9c41242/001-LICENSE` |
| github.com/microsoft/kiota-serialization-json-go | v1.1.2 | MIT | terraform | `components/github.com_microsoft_kiota-serialization-json-go-d97118e786/001-LICENSE` |
| github.com/microsoft/kiota-serialization-multipart-go | v1.1.2 | MIT | terraform | `components/github.com_microsoft_kiota-serialization-multipart-go-99af390560/001-LICENSE` |
| github.com/microsoft/kiota-serialization-text-go | v1.1.3 | MIT | terraform | `components/github.com_microsoft_kiota-serialization-text-go-d5cfa073c1/001-LICENSE` |
| github.com/mitchellh/colorstring | v0.0.0-20190213212951-d06e56a500db | MIT | terraform | `components/github.com_mitchellh_colorstring-1e57b2d313/001-LICENSE` |
| github.com/mitchellh/copystructure | v1.2.0 | MIT | provider, terraform | `components/github.com_mitchellh_copystructure-458a176192/001-LICENSE` |
| github.com/mitchellh/go-homedir | v1.1.0 | MIT | provider, terraform | `components/github.com_mitchellh_go-homedir-cb102dbe44/001-LICENSE` |
| github.com/mitchellh/go-linereader | v0.0.0-20190213213312-1b945b3263eb | MIT | terraform | `components/github.com_mitchellh_go-linereader-163d560038/001-LICENSE.md` |
| github.com/mitchellh/go-testing-interface | v1.14.1 | MIT | provider, terraform | `components/github.com_mitchellh_go-testing-interface-4c0ed8280f/001-LICENSE` |
| github.com/mitchellh/go-wordwrap | v1.0.0 | MIT | provider | `components/github.com_mitchellh_go-wordwrap-19afc77415/001-LICENSE.md` |
| github.com/mitchellh/go-wordwrap | v1.0.1 | MIT | cli, terraform | `components/github.com_mitchellh_go-wordwrap-5fa4ac8892/001-LICENSE.md` |
| github.com/mitchellh/mapstructure | v1.5.0 | MIT | provider, terraform | `components/github.com_mitchellh_mapstructure-f3ef63a7e5/001-LICENSE` |
| github.com/mitchellh/reflectwalk | v1.0.2 | MIT | provider, terraform | `components/github.com_mitchellh_reflectwalk-67d68365a4/001-LICENSE` |
| github.com/modern-go/concurrent | v0.0.0-20180228061459-e0a39a4cb421 | Apache-2.0 | provider | `components/github.com_modern-go_concurrent-830f72086d/001-LICENSE` |
| github.com/modern-go/concurrent | v0.0.0-20180306012644-bacd9c7ef1dd | Apache-2.0 | terraform | `components/github.com_modern-go_concurrent-98edd29acc/001-LICENSE` |
| github.com/modern-go/reflect2 | v1.0.2 | Apache-2.0 | provider, terraform | `components/github.com_modern-go_reflect2-01a0eb1b82/001-LICENSE` |
| github.com/mozillazg/go-httpheader | v0.3.0 | MIT | terraform | `components/github.com_mozillazg_go-httpheader-6e2f574611/001-LICENSE` |
| github.com/munnerz/goautoneg | v0.0.0-20191010083416-a7dc8b61c822 | BSD-3-Clause | terraform | `components/github.com_munnerz_goautoneg-77900c92ea/001-LICENSE` |
| github.com/nu7hatch/gouuid | v0.0.0-20131221200532-179d4d0c4d8d | MIT | terraform | `components/github.com_nu7hatch_gouuid-c251af1435/001-COPYING` |
| github.com/oklog/run | v1.0.0 | Apache-2.0 | provider | `components/github.com_oklog_run-e47a3296c2/001-LICENSE` |
| github.com/oklog/run | v1.1.0 | Apache-2.0 | terraform | `components/github.com_oklog_run-7fb0ec0fc9/001-LICENSE` |
| github.com/oracle/oci-go-sdk/v65 | v65.89.1 | Apache-2.0 | terraform | `components/github.com_oracle_oci-go-sdk_v65-52a9c12cdc/001-LICENSE.txt`<br>`components/github.com_oracle_oci-go-sdk_v65-52a9c12cdc/002-NOTICE.txt` |
| github.com/packer-community/winrmcp | v0.0.0-20221126162354-6e900dd2c68f | MIT | terraform | `components/github.com_packer-community_winrmcp-f7d485f653/001-LICENSE` |
| github.com/pkg/browser | v0.0.0-20240102092130-5ac0b6a4141c | BSD-2-Clause | terraform | `components/github.com_pkg_browser-2922cd051e/001-LICENSE` |
| github.com/pkg/errors | v0.9.1 | BSD-2-Clause | terraform | `components/github.com_pkg_errors-94dd5aaff8/001-LICENSE` |
| github.com/posener/complete | v1.2.3 | MIT | terraform | `components/github.com_posener_complete-b2ab2a9560/001-LICENSE.txt` |
| github.com/prometheus/client_golang | v1.24.1 | Apache-2.0 AND BSD-3-Clause | terraform | `components/github.com_prometheus_client_golang-4e2926491d/001-LICENSE`<br>`components/github.com_prometheus_client_golang-4e2926491d/002-LICENSE`<br>`components/github.com_prometheus_client_golang-4e2926491d/003-NOTICE` |
| github.com/prometheus/client_model | v0.6.2 | Apache-2.0 | terraform | `components/github.com_prometheus_client_model-36c435047b/001-LICENSE`<br>`components/github.com_prometheus_client_model-36c435047b/002-NOTICE` |
| github.com/prometheus/common | v0.70.1 | Apache-2.0 | terraform | `components/github.com_prometheus_common-8e98112911/001-LICENSE`<br>`components/github.com_prometheus_common-8e98112911/002-NOTICE` |
| github.com/prometheus/otlptranslator | v1.0.0 | Apache-2.0 | terraform | `components/github.com_prometheus_otlptranslator-9412d2b2eb/001-LICENSE` |
| github.com/prometheus/procfs | v0.21.1 | Apache-2.0 | terraform | `components/github.com_prometheus_procfs-02a3ebf492/001-LICENSE`<br>`components/github.com_prometheus_procfs-02a3ebf492/002-NOTICE` |
| github.com/ProtonMail/go-crypto | v1.1.3 | BSD-3-Clause | terraform | `components/github.com_ProtonMail_go-crypto-7df7830983/001-LICENSE`<br>`components/github.com_ProtonMail_go-crypto-7df7830983/002-PATENTS` |
| github.com/shopspring/decimal | v1.4.0 | MIT | terraform | `components/github.com_shopspring_decimal-3834d317ce/001-LICENSE` |
| github.com/sony/gobreaker | v0.5.0 | MIT | terraform | `components/github.com_sony_gobreaker-23cbebd052/001-LICENSE` |
| github.com/spf13/afero | v1.15.0 | Apache-2.0 | terraform | `components/github.com_spf13_afero-b8e14e1460/001-LICENSE.txt` |
| github.com/spf13/cast | v1.7.0 | MIT | terraform | `components/github.com_spf13_cast-d6ec50f211/001-LICENSE` |
| github.com/spf13/pflag | v1.0.10 | BSD-3-Clause | terraform | `components/github.com_spf13_pflag-80d3641cd7/001-LICENSE` |
| github.com/spiffe/go-spiffe/v2 | v2.7.0 | Apache-2.0 | terraform | `components/github.com_spiffe_go-spiffe_v2-8f23677955/001-LICENSE` |
| github.com/std-uritemplate/std-uritemplate/go/v2 | v2.0.10 | Apache-2.0 | terraform | `components/github.com_std-uritemplate_std-uritemplate_go_v2-96e092c731/001-LICENSE` |
| github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common | v1.0.588 | Apache-2.0 | terraform | `components/github.com_tencentcloud_tencentcloud-sdk-go_tencentcloud_common-3febacaa6c/001-LICENSE` |
| github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sts | v1.0.588 | Apache-2.0 | terraform | `components/github.com_tencentcloud_tencentcloud-sdk-go_tencentcloud_sts-4900c97ac0/001-LICENSE` |
| github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tag | v1.0.233 | Apache-2.0 | terraform | `components/github.com_tencentcloud_tencentcloud-sdk-go_tencentcloud_tag-db83866047/001-LICENSE` |
| github.com/tencentyun/cos-go-sdk-v5 | v0.7.42 | MIT | terraform | `components/github.com_tencentyun_cos-go-sdk-v5-f01ef4d9a8/001-LICENSE` |
| github.com/tjfoc/gmsm | v1.4.1 | Apache-2.0 | provider | `components/github.com_tjfoc_gmsm-90d1d0fedc/001-LICENSE` |
| github.com/ulikunitz/xz | v0.5.15 | BSD-3-Clause | terraform | `components/github.com_ulikunitz_xz-6ddf44b39f/001-LICENSE` |
| github.com/vmihailenco/msgpack | v4.0.4+incompatible | BSD-2-Clause | provider, terraform | `components/github.com_vmihailenco_msgpack-361f24ebee/001-LICENSE` |
| github.com/vmihailenco/msgpack/v4 | v4.3.12 | BSD-2-Clause | provider | `components/github.com_vmihailenco_msgpack_v4-4ac7f48ce8/001-LICENSE` |
| github.com/vmihailenco/msgpack/v5 | v5.4.1 | BSD-2-Clause | terraform | `components/github.com_vmihailenco_msgpack_v5-684e8ca8e6/001-LICENSE` |
| github.com/vmihailenco/tagparser | v0.1.1 | BSD-2-Clause | provider | `components/github.com_vmihailenco_tagparser-0ff42a382d/001-LICENSE` |
| github.com/vmihailenco/tagparser/v2 | v2.0.0 | BSD-2-Clause | terraform | `components/github.com_vmihailenco_tagparser_v2-a8fd742ed8/001-LICENSE` |
| github.com/x448/float16 | v0.8.4 | MIT | terraform | `components/github.com_x448_float16-bf5b0184ba/001-LICENSE` |
| github.com/xanzy/ssh-agent | v0.3.3 | Apache-2.0 | terraform | `components/github.com_xanzy_ssh-agent-c28e5f9c2b/001-LICENSE` |
| github.com/xlab/treeprint | v0.0.0-20161029104018-1d6e34225557 | MIT | terraform | `components/github.com_xlab_treeprint-a279e3d01c/001-LICENSE` |
| github.com/youmark/pkcs8 | v0.0.0-20240726163527-a2c0da244d78 | MIT | terraform | `components/github.com_youmark_pkcs8-f60e08c419/001-LICENSE` |
| github.com/zclconf/go-cty | v1.11.0 | MIT | provider | `components/github.com_zclconf_go-cty-66e0361730/001-LICENSE` |
| github.com/zclconf/go-cty | v1.16.3 | MIT | cli | `components/github.com_zclconf_go-cty-fa558858d8/001-LICENSE` |
| github.com/zclconf/go-cty | v1.18.1 | MIT | terraform | `components/github.com_zclconf_go-cty-2f05604c51/001-LICENSE` |
| github.com/zclconf/go-cty-yaml | v1.1.0 | Apache-2.0 | terraform | `components/github.com_zclconf_go-cty-yaml-2b819a05fb/001-LICENSE`<br>`components/github.com_zclconf_go-cty-yaml-2b819a05fb/002-LICENSE.libyaml`<br>`components/github.com_zclconf_go-cty-yaml-2b819a05fb/003-NOTICE` |
| go.mongodb.org/mongo-driver | v1.12.0 | Apache-2.0 | provider | `components/go.mongodb.org_mongo-driver-334caf078e/001-LICENSE` |
| go.opentelemetry.io/auto/sdk | v1.2.1 | Apache-2.0 | terraform | `components/go.opentelemetry.io_auto_sdk-577798e91b/001-LICENSE` |
| go.opentelemetry.io/contrib/bridges/prometheus | v0.68.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_bridges_prometheus-7a3df18c48/001-LICENSE` |
| go.opentelemetry.io/contrib/detectors/gcp | v1.44.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_detectors_gcp-28e533d090/001-LICENSE` |
| go.opentelemetry.io/contrib/exporters/autoexport | v0.68.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_exporters_autoexport-5cdf83008b/001-LICENSE` |
| go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws | v0.67.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_instrumentation_github.com_aws_aws-sdk-go-v2-ca9f712c77/001-LICENSE` |
| go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc | v0.63.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_instrumentation_google.golang.org_grpc_otelg-e96b7daa7b/001-LICENSE` |
| go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp | v0.61.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_contrib_instrumentation_net_http_otelhttp-6156c9acce/001-LICENSE` |
| go.opentelemetry.io/otel | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel-4e1ab030eb/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc | v0.21.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlplog_otlploggrpc-f067a02b6d/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp | v0.21.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlplog_otlploghttp-aca1877624/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlpmetric_otlpmetricgrpc-cbdfdf928a/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlpmetric_otlpmetrichttp-b046ff0998/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlptrace | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlptrace-b446b28119/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlptrace_otlptracegrpc-1e93961759/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_otlp_otlptrace_otlptracehttp-7b4b9c90e5/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/prometheus | v0.67.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_prometheus-560456781d/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/stdout/stdoutlog | v0.21.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_stdout_stdoutlog-51b0516735/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/stdout/stdoutmetric | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_stdout_stdoutmetric-a2babd7745/001-LICENSE` |
| go.opentelemetry.io/otel/exporters/stdout/stdouttrace | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_exporters_stdout_stdouttrace-6d84ab29bd/001-LICENSE` |
| go.opentelemetry.io/otel/log | v0.21.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_log-062a8bca71/001-LICENSE` |
| go.opentelemetry.io/otel/metric | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_metric-990395051d/001-LICENSE` |
| go.opentelemetry.io/otel/sdk | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_sdk-26c2f13d9d/001-LICENSE` |
| go.opentelemetry.io/otel/sdk/log | v0.21.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_sdk_log-20e6ac5415/001-LICENSE` |
| go.opentelemetry.io/otel/sdk/metric | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_sdk_metric-abf6b090ef/001-LICENSE` |
| go.opentelemetry.io/otel/trace | v1.45.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_otel_trace-14dcc90990/001-LICENSE` |
| go.opentelemetry.io/proto/otlp | v1.11.0 | Apache-2.0 | terraform | `components/go.opentelemetry.io_proto_otlp-b26cce3a3b/001-LICENSE` |
| golang.org/stdlib | go1.26.10 | BSD-3-Clause | provider, terraform | `components/golang.org_stdlib-51001d3261/LICENSE`<br>`components/golang.org_stdlib-51001d3261/PATENTS` |
| golang.org/stdlib | go1.27.4 | BSD-3-Clause | cli | `components/golang.org_stdlib-bb5d936b4b/LICENSE`<br>`components/golang.org_stdlib-bb5d936b4b/PATENTS` |
| golang.org/x/crypto | v0.14.0 | BSD-3-Clause | provider | `components/golang.org_x_crypto-fe94e9f15c/001-LICENSE`<br>`components/golang.org_x_crypto-fe94e9f15c/002-PATENTS` |
| golang.org/x/crypto | v0.58.0 | BSD-3-Clause | terraform | `components/golang.org_x_crypto-4182e4eea1/001-LICENSE`<br>`components/golang.org_x_crypto-4182e4eea1/002-PATENTS` |
| golang.org/x/exp | v0.0.0-20250506013437-ce4c2cf36ca6 | BSD-3-Clause | terraform | `components/golang.org_x_exp-2eaf3991c8/001-LICENSE`<br>`components/golang.org_x_exp-2eaf3991c8/002-PATENTS` |
| golang.org/x/mod | v0.41.0 | BSD-3-Clause | terraform | `components/golang.org_x_mod-a7d228f736/001-LICENSE`<br>`components/golang.org_x_mod-a7d228f736/002-PATENTS` |
| golang.org/x/net | v0.17.0 | BSD-3-Clause | provider | `components/golang.org_x_net-948755071f/001-LICENSE`<br>`components/golang.org_x_net-948755071f/002-PATENTS` |
| golang.org/x/net | v0.62.0 | BSD-3-Clause | terraform | `components/golang.org_x_net-90f4b461a2/001-LICENSE`<br>`components/golang.org_x_net-90f4b461a2/002-PATENTS` |
| golang.org/x/oauth2 | v0.36.0 | BSD-3-Clause | terraform | `components/golang.org_x_oauth2-cd1e020970/001-LICENSE` |
| golang.org/x/sync | v0.24.0 | BSD-3-Clause | terraform | `components/golang.org_x_sync-9597364879/001-LICENSE`<br>`components/golang.org_x_sync-9597364879/002-PATENTS` |
| golang.org/x/sys | v0.13.0 | BSD-3-Clause | provider | `components/golang.org_x_sys-004e545920/001-LICENSE`<br>`components/golang.org_x_sys-004e545920/002-PATENTS` |
| golang.org/x/sys | v0.49.0 | BSD-3-Clause | terraform | `components/golang.org_x_sys-1e7b1aaf85/001-LICENSE`<br>`components/golang.org_x_sys-1e7b1aaf85/002-PATENTS` |
| golang.org/x/term | v0.47.0 | BSD-3-Clause | terraform | `components/golang.org_x_term-90b006a725/001-LICENSE`<br>`components/golang.org_x_term-90b006a725/002-PATENTS` |
| golang.org/x/text | v0.13.0 | BSD-3-Clause | provider | `components/golang.org_x_text-e1505ca7bf/001-LICENSE`<br>`components/golang.org_x_text-e1505ca7bf/002-PATENTS` |
| golang.org/x/text | v0.25.0 | BSD-3-Clause | cli | `components/golang.org_x_text-42c7300f9a/001-LICENSE`<br>`components/golang.org_x_text-42c7300f9a/002-PATENTS` |
| golang.org/x/text | v0.43.0 | BSD-3-Clause | terraform | `components/golang.org_x_text-0d1e2d67ae/001-LICENSE`<br>`components/golang.org_x_text-0d1e2d67ae/002-PATENTS` |
| golang.org/x/time | v0.15.0 | BSD-3-Clause | terraform | `components/golang.org_x_time-45c2972ee8/001-LICENSE`<br>`components/golang.org_x_time-45c2972ee8/002-PATENTS` |
| google.golang.org/api | v0.271.0 | BSD-3-Clause | terraform | `components/google.golang.org_api-6ad0b0b34b/001-LICENSE`<br>`components/google.golang.org_api-6ad0b0b34b/002-LICENSE` |
| google.golang.org/genproto | v0.0.0-20230410155749-daa745c078e1 | Apache-2.0 | provider | `components/google.golang.org_genproto-fe84d828eb/001-LICENSE` |
| google.golang.org/genproto | v0.0.0-20260128011058-8636f8732409 | Apache-2.0 | terraform | `components/google.golang.org_genproto-75c465f40f/001-LICENSE` |
| google.golang.org/genproto/googleapis/api | v0.0.0-20260803160001-6ac0973c030d | Apache-2.0 | terraform | `components/google.golang.org_genproto_googleapis_api-ad0fcd0c23/001-LICENSE` |
| google.golang.org/genproto/googleapis/rpc | v0.0.0-20260803160001-6ac0973c030d | Apache-2.0 | terraform | `components/google.golang.org_genproto_googleapis_rpc-7933c392c3/001-LICENSE` |
| google.golang.org/grpc | v1.56.3 | Apache-2.0 | provider | `components/google.golang.org_grpc-3ee4aa35bf/001-LICENSE`<br>`components/google.golang.org_grpc-3ee4aa35bf/002-NOTICE.txt` |
| google.golang.org/grpc | v1.83.2 | Apache-2.0 | terraform | `components/google.golang.org_grpc-e991380da5/001-LICENSE`<br>`components/google.golang.org_grpc-e991380da5/002-NOTICE.txt` |
| google.golang.org/protobuf | v1.30.0 | BSD-3-Clause | provider | `components/google.golang.org_protobuf-41adffb239/001-LICENSE`<br>`components/google.golang.org_protobuf-41adffb239/002-PATENTS` |
| google.golang.org/protobuf | v1.36.11 | BSD-3-Clause | terraform | `components/google.golang.org_protobuf-7a39b7b8e4/001-LICENSE`<br>`components/google.golang.org_protobuf-7a39b7b8e4/002-PATENTS` |
| gopkg.in/evanphx/json-patch.v4 | v4.12.0 | BSD-3-Clause | terraform | `components/gopkg.in_evanphx_json-patch.v4-b2a6171ac0/001-LICENSE` |
| gopkg.in/inf.v0 | v0.9.1 | BSD-3-Clause | terraform | `components/gopkg.in_inf.v0-1f23527798/001-LICENSE` |
| gopkg.in/ini.v1 | v1.66.2 | Apache-2.0 | terraform | `components/gopkg.in_ini.v1-c33f99efd7/001-LICENSE` |
| gopkg.in/ini.v1 | v1.67.0 | Apache-2.0 | provider | `components/gopkg.in_ini.v1-382160fb5a/001-LICENSE` |
| gopkg.in/yaml.v3 | v3.0.1 | MIT | provider, terraform | `components/gopkg.in_yaml.v3-491112fe16/001-LICENSE`<br>`components/gopkg.in_yaml.v3-491112fe16/002-NOTICE` |
| hcs-tf |  | NOASSERTION | cli | `components/hcs-tf-ed164879e7/PROJECT_LICENSE_PENDING.txt` |
| k8s.io/api | v0.33.0 | Apache-2.0 | terraform | `components/k8s.io_api-aef670c8cf/001-LICENSE` |
| k8s.io/apimachinery | v0.33.0 | Apache-2.0 AND BSD-3-Clause | terraform | `components/k8s.io_apimachinery-e652a51587/001-LICENSE`<br>`components/k8s.io_apimachinery-e652a51587/002-LICENSE`<br>`components/k8s.io_apimachinery-e652a51587/003-PATENTS` |
| k8s.io/client-go | v0.33.0 | Apache-2.0 | terraform | `components/k8s.io_client-go-20440b6dd1/001-LICENSE`<br>`components/k8s.io_client-go-20440b6dd1/002-LICENSE`<br>`components/k8s.io_client-go-20440b6dd1/003-PATENTS` |
| k8s.io/klog/v2 | v2.130.1 | Apache-2.0 | terraform | `components/k8s.io_klog_v2-8b4ca8ba96/001-LICENSE` |
| k8s.io/kube-openapi | v0.0.0-20250318190949-c8a335a9a2ff | Apache-2.0 AND BSD-3-Clause | terraform | `components/k8s.io_kube-openapi-bb9cacf262/001-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/002-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/003-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/004-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/005-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/006-LICENSE`<br>`components/k8s.io_kube-openapi-bb9cacf262/007-LICENSE` |
| k8s.io/utils | v0.0.0-20241104100929-3ea5e8cea738 | Apache-2.0 AND BSD-3-Clause | terraform | `components/k8s.io_utils-95232d51b8/001-LICENSE`<br>`components/k8s.io_utils-95232d51b8/002-PATENTS`<br>`components/k8s.io_utils-95232d51b8/003-LICENSE`<br>`components/k8s.io_utils-95232d51b8/004-PATENTS`<br>`components/k8s.io_utils-95232d51b8/005-LICENSE`<br>`components/k8s.io_utils-95232d51b8/006-LICENSE`<br>`components/k8s.io_utils-95232d51b8/007-PATENTS` |
| sigs.k8s.io/json | v0.0.0-20241010143419-9aa6b5e7a4b3 | Apache-2.0 | terraform | `components/sigs.k8s.io_json-9ded3edfe4/001-LICENSE` |
| sigs.k8s.io/randfill | v1.0.0 | Apache-2.0 | terraform | `components/sigs.k8s.io_randfill-de5b326404/001-LICENSE`<br>`components/sigs.k8s.io_randfill-de5b326404/002-NOTICE` |
| sigs.k8s.io/structured-merge-diff/v4 | v4.6.0 | Apache-2.0 | terraform | `components/sigs.k8s.io_structured-merge-diff_v4-65a98bcb89/001-LICENSE` |
| sigs.k8s.io/yaml | v1.4.0 | Apache-2.0 | terraform | `components/sigs.k8s.io_yaml-2c0536d144/001-LICENSE`<br>`components/sigs.k8s.io_yaml-2c0536d144/002-LICENSE.libyaml`<br>`components/sigs.k8s.io_yaml-2c0536d144/003-NOTICE`<br>`components/sigs.k8s.io_yaml-2c0536d144/004-LICENSE`<br>`components/sigs.k8s.io_yaml-2c0536d144/005-NOTICE`<br>`components/sigs.k8s.io_yaml-2c0536d144/006-LICENSE` |
| software.sslmate.com/src/go-pkcs12 | v0.4.0 | BSD-3-Clause | terraform | `components/software.sslmate.com_src_go-pkcs12-faf0536d1c/001-LICENSE` |

## Audit method

The component versions were read from each fixed binary with `go version -m`. Package-to-module mapping came from `go list -deps`; SPDX identifiers and file evidence came from `go-licenses csv`. Linux and Windows package graphs were audited independently. The SBOM is SPDX 2.3 JSON. License texts were copied from the exact audited module versions.

This inventory is release evidence, not a legal conclusion. A qualified release reviewer must resolve the project license assertion and assess distribution obligations before publication.

