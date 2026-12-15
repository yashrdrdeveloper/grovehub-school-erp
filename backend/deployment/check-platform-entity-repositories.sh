#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
python3 - "$repo_root/backend/projects/platform/services" <<'PY'
from pathlib import Path
import re
import sys

services = Path(sys.argv[1])
failures: list[str] = []

# Discover persisted entities from their model annotations, independently of
# repository annotations. Value objects without @Entity (for example
# ContactIdentity) are intentionally outside the persistence inventory.
entities: dict[tuple[str, str], Path] = {}
entity_tables: dict[str, tuple[str, str]] = {}
entity_annotation = re.compile(r"(?m)^\s*//\s*@Entity\s+([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*)\s*$")
struct_decl = re.compile(r"(?m)^type\s+([A-Za-z][A-Za-z0-9_]*)\s+struct\b")
for model in sorted(services.glob("*/internal/app/entity/*.go")):
    source = model.read_text(encoding="utf-8")
    annotations = entity_annotation.findall(source)
    if not annotations:
        continue
    if len(annotations) != 1:
        failures.append(f"{model}: expected exactly one @Entity table annotation")
        continue
    structs = struct_decl.findall(source)
    if len(structs) != 1:
        failures.append(f"{model}: annotated entity file must declare exactly one struct")
        continue
    service = model.parents[3].name
    name = structs[0]
    table = ".".join(annotations[0])
    key = (service, name)
    if key in entities:
        failures.append(f"{model}: duplicate persisted entity {service}/{name}")
    entities[key] = model
    if table in entity_tables:
        failures.append(f"{model}: table {table} is also owned by {entity_tables[table]}")
    entity_tables[table] = key

repositories: dict[tuple[str, str], Path] = {}
repo_annotation = re.compile(r"(?m)^\s*//\s*@Repository\s+entity=([A-Za-z][A-Za-z0-9_]*)\s*$")
write_table = re.compile(r"\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+([a-z][a-z0-9_]*\.[a-z][a-z0-9_]*)\b", re.IGNORECASE)
# Parse both default and aliased imports. Aliases must not hide service-layer or
# implementation dependencies from repository architecture enforcement.
import_spec = re.compile(r'(?m)^\s*(?:(\w+)\s+)?"([^"]+)"')
repo_impl_import = re.compile(r'grovehub/services/[^\"]+/internal/app/repository/[^\"]+/impl$')
# Detect writes expressed through GORM APIs as well as raw SQL constants. The
# table map is cross-checked against the entity annotations discovered above.
model_mutation = re.compile(r"\.(?:Create|Save|Delete)\s*\(\s*&\s*entity\.([A-Za-z][A-Za-z0-9_]*)\s*\{", re.DOTALL)
model_update = re.compile(r"\.Model\s*\(\s*&?\s*entity\.([A-Za-z][A-Za-z0-9_]*)\s*\{[^}]*\}\s*\)\s*\.(?:Updates|UpdateColumns|Delete)\s*\(", re.DOTALL)
entity_value = re.compile(r"(?m)(?:var\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(?::=|=)\s*entity\.([A-Za-z][A-Za-z0-9_]*)\s*\{")
variable_mutation = re.compile(r"\.(?:Create|Save|Delete)\s*\(\s*&\s*([A-Za-z_][A-Za-z0-9_]*)\b")
variable_model_update = re.compile(r"\.Model\s*\(\s*&?\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)\s*\.(?:Updates|UpdateColumns|Delete)\s*\(")
# Resolve mutations from the actual @Entity struct declaration, not the model
# filename (which can legitimately use an older or abbreviated file name).
entity_by_name = {(service, name): name for (service, name) in entities}
workflow_repositories = {
    "authority", "authorization", "ownership", "projectcatalog",
    "rbacprovision", "registry", "schema", "storage",
}
for service_dir in sorted(services.iterdir()):
    repository_root = service_dir / "internal/app/repository"
    if not repository_root.is_dir():
        continue
    for resource in sorted(path for path in repository_root.iterdir() if path.is_dir()):
        if resource.name in {"constants", "helpers"}:
            continue
        if resource.name in workflow_repositories:
            failures.append(f"{resource}: workflow/read-model repository package is prohibited; relocate its responsibility to the owning service operation or read model")
        key_matches = [key for key in entities if key[0] == service_dir.name and key[1].lower() == resource.name]
        if len(key_matches) != 1:
            failures.append(f"{resource}: repository resource has no matching persisted entity (workflow/read-model resources are not allowed here)")
            continue
        key = key_matches[0]
        contracts = sorted(resource.glob("*.go"))
        expected_contract = resource / f"{resource.name}.go"
        if len(contracts) != 1 or contracts[0] != expected_contract:
            found = ", ".join(path.name for path in contracts) or "(none)"
            failures.append(f"{resource}: root must contain only {expected_contract.name}; found {found}")
        if not expected_contract.is_file():
            failures.append(f"{resource}: missing entity repository contract {expected_contract.name}")
        else:
            source = expected_contract.read_text(encoding="utf-8")
            annotations = repo_annotation.findall(source)
            if annotations != [key[1]]:
                failures.append(f"{expected_contract}: expected exactly one @Repository entity={key[1]} annotation")
        if key in repositories:
            failures.append(f"{resource}: duplicate repository resource for {key[0]}/{key[1]} (also {repositories[key]})")
        repositories[key] = resource

        table_owner = next((table for table, owner in entity_tables.items() if owner == key), None)
        for source_file in sorted(resource.rglob("*.go")):
            contents = source_file.read_text(encoding="utf-8")
            for _, imported in import_spec.findall(contents):
                if not imported.startswith("grovehub/services/"):
                    continue
                if "/internal/app/services/" in imported or "/internal/app/validators/" in imported or "/internal/app/mappers/" in imported or "/internal/app/events/" in imported or "/internal/app/providers/" in imported or "/internal/app/adapters/" in imported:
                    failures.append(f"{source_file}: repository imports service-owned behavior {imported}")
                if repo_impl_import.fullmatch(imported):
                    failures.append(f"{source_file}: repository imports another repository implementation {imported}")
            if "helpers" in source_file.relative_to(resource).parts and (
                "TransactionDB(" in contents
                or re.search(r"\.(?:Exec|Raw|Create|Save|Delete|Updates?|Model|Table|Where|Find|Take|First|Count)\s*\(", contents)
            ):
                failures.append(f"{source_file}: shared repository helper contains persistence/workflow coordination; move entity persistence into its repository implementation")
            for table in write_table.findall(contents):
                normalized = table.lower()
                if normalized in entity_tables and normalized != table_owner:
                    failures.append(f"{source_file}: {key[1]} repository writes foreign entity table {normalized} owned by {entity_tables[normalized][1]}")
            declared_entities = dict((name, entity_type) for name, entity_type in entity_value.findall(contents))
            mutated_models = set(model_mutation.findall(contents) + model_update.findall(contents))
            mutated_models.update(declared_entities[name] for name in variable_mutation.findall(contents) + variable_model_update.findall(contents) if name in declared_entities)
            for model_name in mutated_models:
                owner_name = entity_by_name.get((service_dir.name, model_name))
                if owner_name and owner_name != key[1]:
                    failures.append(f"{source_file}: {key[1]} repository performs GORM mutation of foreign entity {owner_name}")

    # Cross-entity workflows may coordinate repositories in services, but SQL
    # persistence remains owned by the matching entity repository.
    application_root = service_dir / "internal/app/services"
    if application_root.is_dir():
        for source_file in sorted(application_root.rglob("*.go")):
            contents = source_file.read_text(encoding="utf-8")
            for table in write_table.findall(contents):
                normalized = table.lower()
                if normalized in entity_tables:
                    failures.append(f"{source_file}: service operation performs direct persistence to {normalized}; use its entity-owned repository")
            declared_entities = dict((name, entity_type) for name, entity_type in entity_value.findall(contents))
            mutated_models = set(model_mutation.findall(contents) + model_update.findall(contents))
            mutated_models.update(declared_entities[name] for name in variable_mutation.findall(contents) + variable_model_update.findall(contents) if name in declared_entities)
            for model_name in mutated_models:
                owner_name = entity_by_name.get((service_dir.name, model_name))
                if owner_name:
                    failures.append(f"{source_file}: service operation performs direct GORM persistence to entity {owner_name}; use its entity-owned repository")

missing = sorted(set(entities) - set(repositories))
extra = sorted(set(repositories) - set(entities))
for service, entity in missing:
    failures.append(f"{service}: persisted entity {entity} has no entity-owned repository resource")
for service, entity in extra:
    failures.append(f"{service}: repository resource exists without persisted entity {entity}")

if len(repositories) != len(entities):
    failures.append(f"entity/repository inventory mismatch: {len(entities)} persisted entities, {len(repositories)} repositories")

if failures:
    print("Platform entity repository ownership check failed:", file=sys.stderr)
    print("\n".join(f"- {item}" for item in failures), file=sys.stderr)
    sys.exit(1)
print(f"Platform entity repository ownership check passed ({len(entities)} independently discovered persisted entities and matching entity repositories).")
PY
