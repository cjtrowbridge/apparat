"""Assemble the global chat prompt candidate from reviewed text and pinned Git objects.
Run explicitly when editing the prompt. Ordinary builds consume no generator output.
"""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess


ROOT = Path(__file__).resolve().parents[1]
DIRECTORY = ROOT / "docs" / "global-chat-prompt"
FRAMEWORK = ROOT / "agentic-pipelines"
REVISION = "51a17b0cff0bde9baf9473adacb1c0c11a50d4a7"
ENDING = 'Respond only with “Ready.” once you have finished reading the system prompt. You will then receive the user prompt.'


def git(*arguments):
    return subprocess.check_output(["git", "-C", str(FRAMEWORK), *arguments])


def assemble():
    listing = git("ls-tree", "-rz", REVISION)
    paths = []
    sections = []
    for record in listing.split(b"\0"):
        if not record:
            continue
        metadata, name = record.split(b"\t", 1)
        mode, kind, object_id = metadata.split()
        path = name.decode("utf-8")
        if kind != b"blob" or mode not in (b"100644", b"100755"):
            raise ValueError(f"Review unsupported tree entry: {path}")
        if path.startswith("assets/pdf-fonts/") and path.endswith(".ttf"):
            paths.append(f"{path} [binary font; contents omitted]")
            continue
        content = git("cat-file", "blob", object_id.decode("ascii"))
        content.decode("utf-8")
        if b"\0" in content:
            raise ValueError(f"Review binary input: {path}")
        paths.append(path)
        header = f"\n===== FILE {path} ({len(content)} bytes) =====\n"
        sections.append(header.encode() + content)
    instructions = (DIRECTORY / "instructions.md").read_bytes()
    index = "\n".join(paths).encode()
    return b"".join([instructions, b"\n===== FRAMEWORK FILE INDEX =====\n", index,
                     b"\n", *sections, b"\n===== END FRAMEWORK SNAPSHOT =====\n\n",
                     ENDING.encode()])


# Order is part of the shared prefix. Change these inputs only after review.
COMPACT_FILES = (
    "playbooks/how_to_design_a_pipeline.md",
    "playbooks/how_to_build_pipeline_prompts.md",
    "playbooks/how_to_design_pipeline_validation.md",
    "playbooks/how_to_create_and_maintain_task_execution_plans.md",
    "playbooks/how_to_operate_and_resume_a_pipeline.md",
    "playbooks/how_to_investigate_a_pipeline_entity.md",
    "playbooks/how_to_review_post_run_analysis.md",
    "playbooks/how_to_approve_and_retry_a_failure_cohort.md",
    "playbooks/how_to_audit_existing_pipeline_conformance.md",
    "references/deterministic_and_semantic_authority.md",
    "references/prompt_authoring.md",
    "references/source_packets_and_provider_resilience.md",
    "references/run_evidence_and_continuous_improvement.md",
    "references/deliverable_driven_simplicity.md",
    "references/ollama_performance_optimizations.md",
    "docs/pipeline_state_and_evidence_contract.md",
    "templates/pipeline_package.yaml",
)


def assemble_compact():
    instructions = (DIRECTORY / "instructions.md").read_bytes()
    core, boundary, _ = instructions.partition(b"## Applying the Agentic Pipelines reference\n")
    if not boundary:
        raise ValueError("Review the boundary between Apparat instructions and framework guidance")
    sections = [core, (DIRECTORY / "framework-guide.md").read_bytes()]
    for path in COMPACT_FILES:
        sections.append(f"\n===== {path} =====\n".encode())
        sections.append(git("show", f"{REVISION}:{path}"))
    sections.append(b"\n===== END FRAMEWORK REFERENCE =====\n\n")
    sections.append(ENDING.encode())
    return b"".join(sections)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true",
                        help="verify the existing candidate without writing")
    parser.add_argument("--compact", action="store_true",
                        help="assemble or verify the fixed compact global-chat candidate")
    args = parser.parse_args()
    data = assemble_compact() if args.compact else assemble()
    target = DIRECTORY / ("compact.txt" if args.compact else "system.txt")
    if args.check:
        if not target.is_file() or target.read_bytes() != data:
            parser.exit(1, "Global prompt differs from reviewed inputs.\n")
        if args.compact:
            evidence = json.loads((DIRECTORY / "compact-measurement.json").read_bytes())
            if evidence["sha256"] != hashlib.sha256(data).hexdigest():
                parser.exit(1, "Remeasure the changed compact prompt.\n")
            counts = [group["system_tokens"] for group in evidence["vocabularies"]]
            if not counts or any(value <= 0 or value > 40_000 for value in counts):
                parser.exit(1, "Compact system text exceeds its qualified token budget or lacks counts.\n")
    else:
        target.write_bytes(data)
    print(f"{len(data)} bytes  sha256 {hashlib.sha256(data).hexdigest()}  {target.name}")


if __name__ == "__main__":
    main()
