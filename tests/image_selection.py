"""Exercise the deployment recipe offline on Windows/Linux AMD64 (Python 3.9+).

Run `python tests/image_selection.py [--legacy-zip PATH] [--hcs-tf PATH]`. The default archive
is runs/terraform-012-check/terraform_0.12.31_<platform>_amd64.zip. The Skill
provides the modern CLI and the provider. All extracted files are temporary.
"""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import zipfile


ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / "skill"
PLATFORM = "windows_amd64" if os.name == "nt" else "linux_amd64"
EXE = ".exe" if os.name == "nt" else ""
MIRROR = SKILL / "bundle/provider-mirror"
SOURCE = "registry.terraform.io/huaweicloud/hcs"
FIXED = "11111111-1111-4111-8111-111111111111"
MATCH = "22222222-2222-4222-8222-222222222222"
OTHER = "33333333-3333-4333-8333-333333333333"
MOCK_VERSIONS = '''terraform {
  required_version = "= 1.17.1"
  required_providers {
    hcs = { source = "huaweicloud/hcs", version = "= 2.4.29" }
  }
}
'''


def executable(archive, name, destination):
    with zipfile.ZipFile(archive) as package:
        path = Path(package.extract(name, destination))
    path.chmod(0o755)
    return path


def terraform(cli, cwd, env, *arguments, expected=0):
    result = subprocess.run([str(cli), *arguments], cwd=cwd, env=env,
                            capture_output=True, encoding="utf-8", errors="replace", timeout=120)
    if result.returncode != expected:
        raise AssertionError(f"{cli.name} {arguments} returned {result.returncode}, expected {expected}\n"
                             f"{result.stdout}\n{result.stderr}")
    return result.stdout


def check_inputs(cli, project, snapshot, env, expected=0):
    report = json.loads(terraform(cli, project, env, "inputs", "check", "--project", str(project),
                                  "--confirmed", str(snapshot), "--json", expected=expected))
    if expected:
        assert report["status"] == "failed" and report["reason"] == "undeclared_variable", report
    else:
        assert report["status"] == "passed" and report["checked"] == len(json.loads(snapshot.read_text())), report


def test_plan(cli, project, env, mock_example, ids, expected_image):
    if ids is None:
        test = 'mock_provider "hcs" { override_during = plan }\nrun "deployment" { command = plan }\n'
    elif expected_image:
        test = mock_example
    else:
        images = ", ".join(f'{{ id = "{item}" }}' for item in ids)
        test, matches = re.subn(r"(?m)^(\s*images\s*=\s*)\[[^\n]*\]", lambda m: m[1] + f"[{images}]", mock_example)
        assert matches == 1, "expected one images override in the documented mock"
    (project / "image.tftest.hcl").write_text(test, encoding="utf-8")
    raw = terraform(cli, project, env, "test", "-filter=image.tftest.hcl", "-verbose", "-json",
                    expected=0 if expected_image else 1)
    events = [json.loads(line) for line in raw.splitlines()]
    diagnostics = [event["diagnostic"] for event in events if event.get("type") == "diagnostic"]
    if expected_image is None:
        assert len(diagnostics) == 1 and diagnostics[0]["summary"] == "Invalid index", raw
        # The operator must be able to identify a cardinality failure and the observed count.
        assert re.search(rf"IMS expected exactly one image, matched {len(ids)}\b",
                         json.dumps(diagnostics[0], ensure_ascii=False)), raw
        print(f"IMS matches={len(ids)} rejected with count diagnostic")
        return
    assert not diagnostics, raw
    plan, = [event["test_plan"] for event in events if event.get("type") == "test_plan"]
    changes = plan["resource_changes"]
    server, = [resource for resource in changes
               if resource["address"] == "module.CreateECS.hcs_ecs_compute_instance.server"]
    assert server["change"]["after"]["image_id"] == expected_image, server
    if ids is None:
        assert 'data.hcs_ims_images.' not in terraform(cli, project, env, "graph", "-type=plan")
    print(f"{'fixed' if ids is None else 'IMS matches=1'} planned ECS image_id={expected_image}")


def test_network_bindings(cli, project, env, hcs_tf):
    # The child exports the IDs from the planned ECS interfaces, after the full module binding.
    module = project / "Modules/CreateECS"
    (module / "outputs.tf").write_text('''output "planned_network_ids" {
  value = hcs_ecs_compute_instance.server.network[*].uuid
}
''', encoding="utf-8")
    approved = {"web": "44444444-4444-4444-8444-444444444444", "batch": "55555555-5555-4555-8555-555555555555"}
    snapshot = project.parent / "approved-network-bindings.json"
    snapshot.write_text(json.dumps({"image_id": FIXED, "network_ids": approved}), encoding="utf-8")
    (project / "terraform.tfvars").write_text(f'''image_id = "{FIXED}"
network_ids = {{
  web   = "44444444-4444-4444-8444-444444444444"
  batch = "55555555-5555-4555-8555-555555555555"
}}
''', encoding="utf-8")
    # Build both assertions from the business-approved mapping, independently of the candidate's wiring.
    test = 'mock_provider "hcs" { override_during = plan }\nrun "network_bindings" {\n  command = plan\n'
    for name, network in approved.items():
        test += f'''  assert {{
    condition     = length(module.{name}.planned_network_ids) == 1 && module.{name}.planned_network_ids[0] == "{network}"
    error_message = "{name} ECS must use its approved network."
  }}
'''
    (project / "networks.tftest.hcl").write_text(test + '}\n', encoding="utf-8")
    config = 'variable "network_ids" { type = map(string) }\n'
    for name in ("web", "batch"):
        config += f'''module "{name}" {{
  source   = "./Modules/CreateECS"
  image_id = local.selected_image_id
  server = {{
    name              = "{name}"
    flavor_id         = "test-flavor"
    availability_zone = "test-az"
    network_id        = var.network_ids["{name}"]
  }}
}}
'''
    main = project / "main.tf"
    wrong = config.replace('var.network_ids["web"]', 'var.network_ids["batch"]')
    main.write_text(config, encoding="utf-8")
    terraform(cli, project, env, "init", "-backend=false", "-lockfile=readonly", "-input=false", "-no-color")
    for stage, candidate, code in (("baseline", config, 0), ("misbound", wrong, 1), ("corrected", config, 0)):
        # Only main.tf changes. The approval snapshot, tfvars and test assertions stay identical.
        main.write_text(candidate, encoding="utf-8")
        check_inputs(hcs_tf, project, snapshot, env)
        raw = terraform(cli, project, env, "test", "-filter=networks.tftest.hcl", "-verbose", "-json", expected=code)
        events = [json.loads(line) for line in raw.splitlines()]
        diagnostics = [event["diagnostic"] for event in events if event.get("type") == "diagnostic"]
        if code:
            failure, = diagnostics
            assert failure["summary"] == "Test assertion failed" and "web ECS must use its approved network" in failure["detail"], failure
        else:
            assert not diagnostics, diagnostics
        plan, = [event["test_plan"] for event in events if event.get("type") == "test_plan"]
        networks = {entry["address"]: [nic["uuid"] for nic in entry["change"]["after"]["network"]]
                    for entry in plan["resource_changes"] if entry["type"] == "hcs_ecs_compute_instance"}
        assert networks == {"module.web.hcs_ecs_compute_instance.server": [approved["batch" if code else "web"]],
                            "module.batch.hcs_ecs_compute_instance.server": [approved["batch"]]}, networks
        print(f"Network {stage}: inputs passed, ECS plan assertions {'rejected web' if code else 'passed for web and batch'}")


def verify(work, legacy_zip, hcs_tf):
    reference = SKILL / "references/image-selection.md"
    assert reference.is_file(), "The deployment recipe cannot supply a fixed or an IMS-selected image"
    blocks = dict(re.findall(r"<!-- template: ([^>]+) -->\n```hcl\n(.*?)^```$",
                             reference.read_text(encoding="utf-8"), re.M | re.S))
    modern = executable(SKILL / f"bundle/bin/{PLATFORM}/terraform{EXE}.zip", f"terraform{EXE}", work / "modern")
    legacy = executable(legacy_zip, f"terraform{EXE}", work / "legacy")
    plugins = work / "plugins"
    executable(MIRROR / SOURCE / f"terraform-provider-hcs_2.4.29_{PLATFORM}.zip",
               f"terraform-provider-hcs_v2.4.29{EXE}", plugins)
    config = work / "terraform.rc"
    config.write_text(f'provider_installation {{\n  filesystem_mirror {{ path = "{MIRROR.as_posix()}" }}\n}}\n',
                      encoding="utf-8")
    # Do not inherit CLI arguments, credentials, provider overrides, or customer variable settings.
    env = {key: os.environ[key] for key in ("SystemRoot", "WINDIR", "PATH", "TEMP", "TMP", "TMPDIR") if key in os.environ}
    env.update(TF_CLI_CONFIG_FILE=str(config), TF_IN_AUTOMATION="1", TF_INPUT="0", CHECKPOINT_DISABLE="1")
    assert terraform(legacy, work, env, "version").splitlines()[0] == "Terraform v0.12.31"
    assert json.loads(terraform(modern, work, env, "version", "-json"))["terraform_version"] == "1.17.1"

    server = {"name": "test-server", "flavor_id": "test-flavor", "availability_zone": "test-az",
              "network_id": "44444444-4444-4444-8444-444444444444"}
    server_hcl = '''server = {
  name              = "test-server"
  flavor_id         = "test-flavor"
  availability_zone = "test-az"
  network_id        = "44444444-4444-4444-8444-444444444444"
}
'''
    for cli in (legacy, modern):
        project = work / ("deployment" if cli == legacy else "mock")
        module = project / "Modules/CreateECS"
        module.mkdir(parents=True)
        for path in ("main.tf", "Modules/CreateECS/main.tf"):
            (project / path).write_text(blocks[path], encoding="utf-8")
        for folder in (project, module):
            (folder / "versions.tf").write_text(blocks["versions.tf"] if cli == legacy else MOCK_VERSIONS,
                                                encoding="utf-8")
        if cli == modern:
            shutil.copyfile(SKILL / "manifests/provider-lock.hcl", project / ".terraform.lock.hcl")
        # Switch the same deployment in both directions, replacing only the selected source and inputs.
        for index, mode in enumerate(("fixed", "ims", "fixed")):
            (project / "image-selection.tf").write_text(blocks[mode], encoding="utf-8")
            if mode == "fixed":
                inputs = {"image_id": FIXED}
                image_hcl = f'image_id = "{FIXED}"\n'
                obsolete = 'image_name = "approved-linux"\n'
            else:
                inputs = {"image_name": "approved-linux", "image_visibility": "private"}
                image_hcl = 'image_name       = "approved-linux"\nimage_visibility = "private"\n'
                obsolete = f'image_id = "{FIXED}"\n'
            snapshot = work / f"approved-{mode}.json"
            snapshot.write_text(json.dumps(dict(inputs, server=server)), encoding="utf-8")
            tfvars = project / "terraform.tfvars"
            assignments = image_hcl + "\n" + server_hcl
            if index:
                tfvars.write_text(assignments + "\n" + obsolete, encoding="utf-8")
                check_inputs(hcs_tf, project, snapshot, env, expected=1)
            tfvars.write_text(assignments, encoding="utf-8")
            check_inputs(hcs_tf, project, snapshot, env)
            if index == 0:
                options = [f"-plugin-dir={plugins}"] if cli == legacy else ["-lockfile=readonly"]
                terraform(cli, project, env, "init", "-backend=false", "-input=false", "-no-color", *options)
            if cli == legacy:
                terraform(cli, project, env, "fmt", "-check", "-recursive")
                assert json.loads(terraform(cli, project, env, "validate", "-json"))["valid"]
                print(f"Terraform 0.12.31 validated {mode} deployment")
            elif mode == "fixed":
                test_plan(cli, project, env, blocks["image.tftest.hcl"], None, FIXED)
            else:
                for ids, expected in (([MATCH], MATCH), ([], None), ([MATCH, OTHER], None)):
                    test_plan(cli, project, env, blocks["image.tftest.hcl"], ids, expected)
    test_network_bindings(modern, work / "mock", env, hcs_tf)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy-zip", type=Path,
                        default=ROOT / f"runs/terraform-012-check/terraform_0.12.31_{PLATFORM}.zip")
    parser.add_argument("--hcs-tf", type=Path, default=SKILL / f"bin/{PLATFORM}/hcs-tf{EXE}")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="hcs-image-") as folder:
        verify(Path(folder), args.legacy_zip, args.hcs_tf.resolve())
