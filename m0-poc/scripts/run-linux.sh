#!/bin/sh
set -eu

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
bundle=$root/bundle
reports=$root/reports
provider=registry.terraform.io/huaweicloud/hcs
mkdir -p "$reports"
evidence=$(mktemp -d "$reports/linux-XXXXXXXX")
config=$evidence/terraform.rc
terraform=$evidence/terraform
steps=$evidence/steps.ndjson
status=failed
stage=setup
: > "$steps"

write_report() {
    cat <<EOF
{
  "status": "$status",
  "last_stage": "$stage",
  "platform": "linux_amd64",
  "kernel": "$(uname -r)",
  "terraform_version": "1.17.1",
  "hcs_provider_version": "2.4.29",
  "evidence_directory": "${evidence##*/}",
  "steps": [
EOF
    sed '$!s/$/,/' "$steps"
    printf '  ]\n}\n'
}
trap 'write_report > "$reports/linux-test-report.json"' EXIT

run() {
    stage=$1
    shift
    code=0
    "$@" > "$evidence/$stage.out" 2> "$evidence/$stage.err" || code=$?
    printf '    {"name": "%s", "exit_code": %s}\n' "$stage" "$code" >> "$steps"
    if [ "$code" -ne 0 ]; then
        cat "$evidence/$stage.err" >&2
        printf '%s exited with %s. See %s.\n' "$stage" "$code" "$evidence" >&2
        exit "$code"
    fi
}

tf() {
    env -i PATH=/usr/bin:/bin CHECKPOINT_DISABLE=1 TF_IN_AUTOMATION=1 \
        TF_CLI_CONFIG_FILE="$config" "$terraform" "$@"
}

test "$(uname -m)" = x86_64
cd "$bundle"
grep 'linux_amd64' "$root/manifests/runtime.sha256" > "$evidence/runtime.sha256"
test "$(wc -l < "$evidence/runtime.sha256")" -eq 2
run runtime_sha256 sha256sum -c "$evidence/runtime.sha256"
cp bin/linux_amd64/terraform "$terraform"
chmod u+x "$terraform"

mirror=$(printf '%s\n' "$bundle/provider-mirror" | sed 's/\\/\\\\/g; s/"/\\"/g; s/[$]{/$${/g; s/%{/%%{/g')
cat > "$config" <<EOF
disable_checkpoint = true
provider_installation {
  filesystem_mirror {
    path    = "$mirror"
    include = ["$provider"]
  }
}
EOF

run version tf version -json
grep -q '"terraform_version": "1\.17\.1"' "$evidence/version.out"
grep -q '"platform": "linux_amd64"' "$evidence/version.out"

for fixture in vpc subnet; do
    cp -R "$root/fixtures/$fixture" "$evidence/$fixture"
    cd "$evidence/$fixture"
    run "$fixture-init" tf init -backend=false -input=false -no-color
    if [ "$fixture" = vpc ]; then
        run hcs-schema tf providers schema -json
        grep -q '"hcs_vpc":' "$evidence/hcs-schema.out"
        grep -q '"hcs_vpc_subnet":' "$evidence/hcs-schema.out"
    fi
    run "$fixture-fmt" tf fmt -check -diff -no-color
    run "$fixture-validate" tf validate -json -no-color
    run "$fixture-test" tf test -json -no-color -filter=mock.tftest.hcl
    grep '"type":"test_summary"' "$evidence/$fixture-test.out" | grep -q '"passed":1'
done

status=passed
printf 'M0 passed. Evidence: %s\n' "$evidence"
