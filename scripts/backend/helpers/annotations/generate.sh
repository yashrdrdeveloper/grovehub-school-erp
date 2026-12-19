#!/usr/bin/env bash

run_annotation_generator() {
  local description="$1"
  shift
  log_info "${description}"
  (
    cd -- "${BACKEND_DIR}"
    go run "${CORE_MODULE}/annotation/cmd" "$@"
  )
}

generate_entity_tables() {
  local service_dir entity_dir relative_dir output_dir
  for service_dir in "${BACKEND_DIR}"/services/*; do
    [[ -d "${service_dir}" ]] || continue
    for entity_dir in "${service_dir}/entity" "${service_dir}/internal/app/entity"; do
      [[ -d "${entity_dir}" ]] || continue
      if grep -Eq '^[[:space:]]*//[[:space:]]*@Entity[[:space:]]+' "${entity_dir}"/*.go; then
        relative_dir="${entity_dir#${service_dir}/}"
        output_dir="${service_dir}/.generated/${relative_dir}"
        run_annotation_generator "Generating GORM table names for ${service_dir##*/}/${relative_dir}" \
          gormtable "${entity_dir}" "${output_dir}/zz_tables.gen.go"
      fi
    done
  done
}

generate_annotated_sources() {
  run_annotation_generator "Validating annotation targets and rejecting metadata-only directives" check "${BACKEND_DIR}"
  run_annotation_generator "Generating annotated entity builders/accessors" entities "${BACKEND_DIR}"
  generate_entity_tables
  run_annotation_generator "Generating annotated HTTP route registrations" routes "${BACKEND_DIR}"
  run_annotation_generator "Generating annotated in-process client proxies" clients "${BACKEND_DIR}"
  run_annotation_generator "Generating annotated service Accessor forwarding" accessors "${BACKEND_DIR}"
  run_annotation_generator "Generating annotated repository searches" search "${BACKEND_DIR}"
  run_annotation_generator "Generating @PatchRequestDto JSON methods" patchdto "${BACKEND_DIR}"
  run_annotation_generator "Generating strict DTO mappers" mappers "${BACKEND_DIR}"
  run_annotation_generator "Generating domain-owned event schema identifiers" events "${BACKEND_DIR}"
  run_annotation_generator "Generating annotated Ginkgo suites and isolated GoMock implementations" testing "${BACKEND_DIR}" "${CORE_DIR}"
  run_annotation_generator "Generating consolidated Go source overlay" overlay "${BACKEND_DIR}" "${CORE_DIR}"
}
