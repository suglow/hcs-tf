# Upstream source evidence

| Component | Source | SHA256 |
| --- | --- | --- |
| Go 1.26.10 standard library | https://go.dev/dl/go1.26.10.src.tar.gz | `fd63e883ba2f2bfca93c1646b31ebef63e2b1e4d2b317c9789d976a68d81f36f` |
| Go 1.27.4 standard library | https://go.dev/dl/go1.27.4.src.tar.gz | `73cfb8571aec0c01177687db87163d46aa20e9779672772891aa17654d9a6099` |
| HCS Provider 2.4.29 | `bundle/provider-source/terraform-provider-hcs-2.4.29.tar.gz` | Recorded by the official GitHub release audit. |
| Terraform 1.17.1 | https://github.com/hashicorp/terraform/tree/v1.17.1 | The distributed binary corresponds to the fixed signed release in `manifests/sources.json`. |

The Go source checksums came from the official go.dev download manifest and were verified after download. Terraform and the HCS Provider use Go 1.26.10. The `hcs-tf` CLI uses Go 1.27.4. Terraform and HCS Provider official URLs, hashes, signing keys, and signatures are recorded in `manifests/sources.json`, `manifests/upstream/`, and `reports/upstream-signatures.md`.
