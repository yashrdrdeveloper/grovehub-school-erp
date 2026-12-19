const projectTabs = document.getElementById("project-tabs");
const serviceSelect = document.getElementById("service-select");
const accessTabs = document.getElementById("access-tabs");
const serviceTitle = document.getElementById("service-title");
const emptyState = document.getElementById("empty-state");
const loadError = document.getElementById("load-error");
const accessLevels = ["public", "protected", "restricted"];
let services = [];
let selectedProject = "Platform";
let selectedService = "platform-identity";
let selectedAccess = "restricted";
let renderVersion = 0;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function resolveSchema(schema, spec) {
  if (!schema || typeof schema !== "object") return {};
  if (schema.$ref?.startsWith("#/components/schemas/")) {
    const name = schema.$ref.slice("#/components/schemas/".length);
    return resolveSchema(spec.components?.schemas?.[name], spec);
  }
  if (schema.allOf) {
    return schema.allOf.reduce((result, part) => {
      const resolved = resolveSchema(part, spec);
      return { ...result, ...resolved, properties: { ...(result.properties ?? {}), ...(resolved.properties ?? {}) } };
    }, { ...schema });
  }
  return schema;
}

function schemaName(schema) {
  if (!schema) return "—";
  if (schema.$ref) return schema.$ref.split("/").at(-1);
  if (schema.const !== undefined) return String(schema.const);
  if (schema.enum) return schema.enum.join(" | ");
  if (Array.isArray(schema.type)) return schema.type.join(" | ");
  if (schema.type === "array") return `array of ${schemaName(schema.items)}`;
  if (schema.oneOf) return schema.oneOf.map((item) => item.$ref?.split("/").at(-1) ?? schemaName(item)).join(" | ");
  return schema.type ?? "any";
}

function constraints(schema) {
  const values = [];
  for (const key of ["format", "minimum", "maximum", "minLength", "maxLength", "minItems", "maxItems", "default"]) {
    if (schema?.[key] !== undefined) values.push(`${key}: ${schema[key]}`);
  }
  if (schema?.enum) values.push(`Allowed: ${schema.enum.join(", ")}`);
  if (schema?.const !== undefined) values.push(`Value: ${schema.const}`);
  return values.join(" · ");
}

function schemaTable(schema, spec, required = []) {
  const table = element("table", "contract-table");
  const head = element("thead");
  const header = element("tr");
  for (const label of ["Field", "Type", "Required", "Details"]) header.append(element("th", "", label));
  head.append(header);
  table.append(head);
  const body = element("tbody");
  const rows = [];
  function collectFields(current, prefix, requiredFields, depth, seen) {
    if (!current || depth > 4) return;
    const identity = current.$ref ?? `${prefix || "root"}:${Object.keys(current.properties ?? {}).join(",")}`;
    if (seen.has(identity)) return;
    const nextSeen = new Set(seen);
    nextSeen.add(identity);
    const resolved = resolveSchema(current, spec);
    for (const [name, property] of Object.entries(resolved.properties ?? {})) {
      const fieldPath = prefix ? `${prefix}.${name}` : name;
      rows.push({ name: fieldPath, property, required: requiredFields.includes(name) });
      const nested = resolveSchema(property, spec);
      if (nested.properties) collectFields(property, fieldPath, nested.required ?? [], depth + 1, nextSeen);
      if (nested.items && resolveSchema(nested.items, spec).properties) {
        collectFields(nested.items, `${fieldPath}[]`, resolveSchema(nested.items, spec).required ?? [], depth + 1, nextSeen);
      }
    }
  }
  collectFields(schema, "", required, 0, new Set());
  for (const { name, property, required: isRequired } of rows) {
    const row = element("tr");
    row.append(element("td", "contract-field", name));
    row.append(element("td", "contract-type", schemaName(property)));
    row.append(element("td", "", isRequired ? "Yes" : "No"));
    const details = [property.description, constraints(property)].filter(Boolean).join(" · ");
    row.append(element("td", "", details || "—"));
    body.append(row);
  }
  if (rows.length === 0) {
    const row = element("tr");
    const cell = element("td", "contract-empty", "No structured fields are declared for this schema.");
    cell.colSpan = 4;
    row.append(cell);
    body.append(row);
  }
  table.append(body);
  return table;
}

function arrayItem(schema, propertyName, spec) {
  const properties = resolveSchema(schema, spec).properties ?? {};
  return resolveSchema(properties[propertyName], spec).items;
}

function filterTable(schema, spec) {
  const filterItem = arrayItem(schema, "filters", spec);
  if (!filterItem) return null;
  const resolved = resolveSchema(filterItem, spec);
  const variants = resolved.oneOf ?? [filterItem];
  const table = element("table", "contract-table");
  const head = element("thead");
  const header = element("tr");
  for (const label of ["Fields", "Operators", "Value type", "Constraints"]) header.append(element("th", "", label));
  head.append(header);
  table.append(head);
  const body = element("tbody");
  for (const variant of variants) {
    const definition = resolveSchema(variant, spec);
    const properties = definition.properties ?? {};
    const field = resolveSchema(properties.field, spec);
    const operator = resolveSchema(properties.operator, spec);
    const values = resolveSchema(properties.values, spec);
    const row = element("tr");
    row.append(element("td", "contract-field", field.enum?.join(", ") ?? (field.const ?? definition.title ?? "See schema")));
    row.append(element("td", "", operator.enum?.join(", ") ?? "—"));
    row.append(element("td", "", values.items ? schemaName(values.items) : "No values (presence check)"));
    row.append(element("td", "", [constraints(values), values.items && constraints(values.items)].filter(Boolean).join(" · ") || "—"));
    body.append(row);
  }
  table.append(body);
  return table;
}

function sortTable(schema, spec) {
  const sortItem = arrayItem(schema, "sort", spec);
  if (!sortItem) return null;
  const definition = resolveSchema(sortItem, spec);
  const properties = definition.properties ?? {};
  const table = element("table", "contract-table");
  const head = element("thead");
  const header = element("tr");
  for (const label of ["Field", "Direction", "Rule"]) header.append(element("th", "", label));
  head.append(header);
  table.append(head);
  const body = element("tbody");
  const field = resolveSchema(properties.field, spec);
  const direction = resolveSchema(properties.direction, spec);
  const row = element("tr");
  row.append(element("td", "contract-field", field.enum?.join(", ") ?? "See schema"));
  row.append(element("td", "", direction.enum?.join(", ") ?? "ASC | DESC"));
  row.append(element("td", "", [schema.maxItems && `up to ${schema.maxItems} sort keys`, schema.description].filter(Boolean).join(" · ") || "Ordered by request position"));
  body.append(row);
  table.append(body);
  return table;
}

function requestSchema(operation, spec) {
  const content = operation.requestBody?.content ?? {};
  const mediaType = Object.keys(content)[0];
  return { mediaType, schema: mediaType ? content[mediaType].schema : null };
}

function responseSchemas(operation) {
  return Object.entries(operation.responses ?? {}).map(([code, response]) => ({
    code,
    label: response.description || (code.startsWith("2") ? "Success" : "Error"),
    mediaType: Object.keys(response.content ?? {})[0],
    schema: response.content?.[Object.keys(response.content ?? {})[0]]?.schema,
  }));
}

function makeTabSet(container, options, initial, onChange) {
  const tabs = element("div", "contract-tabs");
  tabs.setAttribute("role", "tablist");
  const panel = element("div", "contract-panel");
  function select(value) {
    tabs.querySelectorAll("button").forEach((button) => button.setAttribute("aria-selected", String(button.dataset.value === value)));
    panel.replaceChildren();
    onChange(value, panel);
  }
  for (const option of options) {
    const button = element("button", "contract-tab", option.label);
    button.type = "button";
    button.dataset.value = option.value;
    button.setAttribute("role", "tab");
    button.addEventListener("click", () => select(option.value));
    tabs.append(button);
  }
  container.append(tabs, panel);
  select(initial);
}

function renderRequestPanel(panel, operation, spec) {
  const { mediaType, schema } = requestSchema(operation, spec);
  if (!schema) {
    panel.append(element("p", "contract-empty", "This operation does not accept a request body."));
    return;
  }
  const body = element("div", "contract-request-body");
  body.append(element("p", "contract-note", `${mediaType} · ${operation.requestBody.required ? "Required" : "Optional"} request body`));
  body.append(schemaTable(schema, spec, resolveSchema(schema, spec).required ?? []));
  const filter = filterTable(schema, spec);
  const sort = sortTable(schema, spec);
  const tabs = [{ value: "body", label: "Request schema" }];
  if (filter) tabs.push({ value: "filters", label: "Filter schema" });
  if (sort) tabs.push({ value: "sort", label: "Sort schema" });
  makeTabSet(panel, tabs, "body", (selected, requestPanel) => {
    if (selected === "body") {
      requestPanel.append(body);
    } else if (selected === "filters") {
      requestPanel.append(element("h4", "contract-subheading", "Allowed filter fields and operators"), element("p", "contract-note", "Each row is an allowed field variant. Use only the listed operators and value types."), filter);
    } else {
      requestPanel.append(element("h4", "contract-subheading", "Allowed sort fields"), element("p", "contract-note", "Sort keys are applied in the order supplied by the request."), sort);
    }
  });
}

function renderResponsePanel(panel, response, spec) {
  panel.append(element("p", "contract-note", `${response.mediaType ?? "No response body"} · ${response.label}`));
  if (response.schema) panel.append(schemaTable(response.schema, spec, resolveSchema(response.schema, spec).required ?? []));
  else panel.append(element("p", "contract-empty", "No response schema is declared."));
}

function renderOperationReference(container, path, method, operation, spec) {
  const details = element("details", "contract-operation");
  const summary = element("summary", "contract-operation-summary");
  summary.append(element("span", `method method-${method}`, method.toUpperCase()), element("code", "contract-path", path), element("span", "contract-summary-text", operation.summary ?? operation.operationId ?? "Operation"));
  details.append(summary);
  const body = element("div", "contract-operation-body");
  const content = element("div", "contract-operation-content");
  const description = operation.description ?? "";
  if (description) content.append(element("p", "contract-note", description));
  makeTabSet(content, [{ value: "request", label: "Request" }, { value: "responses", label: "Responses" }], "request", (selected, panel) => {
    if (selected === "request") {
      renderRequestPanel(panel, operation, spec);
      return;
    }
    const responses = responseSchemas(operation);
    if (responses.length === 0) {
      panel.append(element("p", "contract-empty", "No responses are declared."));
      return;
    }
    makeTabSet(panel, responses.map((response) => ({ value: response.code, label: `${response.code} · ${response.label}` })), responses[0].code, (code, responsePanel) => {
      renderResponsePanel(responsePanel, responses.find((response) => response.code === code), spec);
    });
  });
  body.append(content);
  details.append(body);
  container.append(details);
}

function renderContractGuide(spec) {
  const guide = document.getElementById("contract-guide");
  const container = document.getElementById("contract-operations");
  container.replaceChildren();
  const methods = ["get", "post", "put", "patch", "delete"];
  for (const [path, pathItem] of Object.entries(spec.paths ?? {})) {
    for (const method of methods) {
      const operation = pathItem[method];
      if (operation) renderOperationReference(container, path, method, operation, spec);
    }
  }
  guide.hidden = container.childElementCount === 0;
}

function activeService() {
  return services.find((service) => service.key === selectedService);
}

function firstPopulatedTier(service) {
  return accessLevels.find((tier) => service.documents.find((item) => item.tier === tier)?.operations > 0) ?? "restricted";
}

function hasTier(service, tier) {
  return service.documents.some((item) => item.tier === tier && item.operations > 0);
}

function navigate(project, serviceKey, access) {
  const url = new URL(window.location.href);
  url.search = "";
  url.hash = "";
  url.searchParams.set("project", project);
  url.searchParams.set("service", serviceKey);
  url.searchParams.set("access", access);
  window.location.assign(url.toString());
}

function renderProjects() {
  const projects = [...new Set(services.map((service) => service.project))];
  projectTabs.replaceChildren();
  for (const project of projects) {
    const button = document.createElement("button");
    button.type = "button";
    button.role = "tab";
    button.textContent = project;
    button.setAttribute("aria-selected", String(project === selectedProject));
    button.addEventListener("click", () => {
      const nextService = services.find((service) => service.project === project);
      const nextAccess = hasTier(nextService, selectedAccess) ? selectedAccess : firstPopulatedTier(nextService);
      navigate(project, nextService.key, nextAccess);
    });
    projectTabs.append(button);
  }
}

function renderServiceOptions() {
  serviceSelect.replaceChildren();
  for (const service of services.filter((item) => item.project === selectedProject)) {
    const option = document.createElement("option");
    option.value = service.key;
    option.textContent = service.service;
    option.selected = service.key === selectedService;
    serviceSelect.append(option);
  }
  serviceSelect.onchange = () => {
    const nextService = services.find((service) => service.key === serviceSelect.value);
    const nextAccess = hasTier(nextService, selectedAccess) ? selectedAccess : firstPopulatedTier(nextService);
    navigate(selectedProject, nextService.key, nextAccess);
  };
}

function renderAccessTabs(service) {
  accessTabs.replaceChildren();
  for (const documentInfo of service.documents) {
    const button = document.createElement("button");
    button.type = "button";
    button.role = "tab";
    const label = documentInfo.tier[0].toUpperCase() + documentInfo.tier.slice(1);
    button.textContent = `${label} · ${documentInfo.operations}`;
    button.setAttribute("aria-selected", String(documentInfo.tier === selectedAccess));
    button.addEventListener("click", () => {
      navigate(selectedProject, selectedService, documentInfo.tier);
    });
    accessTabs.append(button);
  }
}

async function render() {
  const service = activeService();
  if (!service) return;
  const currentVersion = ++renderVersion;
  renderProjects();
  renderServiceOptions();
  renderAccessTabs(service);
  serviceTitle.textContent = service.title;
  const documentInfo = service.documents.find((item) => item.tier === selectedAccess);
  document.getElementById("swagger-ui").replaceChildren();
  emptyState.hidden = documentInfo.operations !== 0;
  const availableTiers = service.documents
    .filter((item) => item.operations > 0)
    .map((item) => `${item.tier} (${item.operations})`);
  emptyState.textContent = availableTiers.length === 0
    ? `No operations are documented for ${service.service}.`
    : `No ${selectedAccess} operations are documented for ${service.service}. Available tiers: ${availableTiers.join(", ")}.`;
  if (documentInfo.operations === 0) return;
  try {
    const response = await fetch(documentInfo.url);
    if (!response.ok) throw new Error(`API document returned HTTP ${response.status}`);
    if (!response.headers.get("content-type")?.includes("application/json")) {
      throw new Error("API document endpoint did not return JSON");
    }
    const spec = await response.json();
    if (currentVersion !== renderVersion) return;
    loadError.hidden = true;
    renderContractGuide(spec);
    const mount = document.createElement("div");
    mount.id = `swagger-${service.key}-${selectedAccess}`;
    document.getElementById("swagger-ui").append(mount);
    SwaggerUIBundle({
      spec,
      dom_id: `#swagger-${service.key}-${selectedAccess}`,
      deepLinking: true,
      displayRequestDuration: true,
      persistAuthorization: true,
      tryItOutEnabled: true,
      defaultModelsExpandDepth: -1,
      defaultModelExpandDepth: 1,
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
      layout: "BaseLayout",
    });
  } catch (error) {
    if (currentVersion !== renderVersion) return;
    loadError.hidden = false;
    loadError.textContent = `Could not load this API document: ${error.message}`;
  }
}

fetch("/generated/catalog.json")
  .then((response) => {
    if (!response.ok) throw new Error(`Swagger catalog returned HTTP ${response.status}`);
    if (!response.headers.get("content-type")?.includes("application/json")) {
      throw new Error("Swagger catalog endpoint did not return JSON");
    }
    return response.json();
  })
  .then((catalog) => {
    services = catalog;
    if (services.length === 0) throw new Error("Swagger catalog has no services");
    const query = new URLSearchParams(window.location.search);
    const requestedProject = services.some((service) => service.project === query.get("project"))
      ? query.get("project")
      : services[0].project;
    const requestedService = services.find((service) => service.key === query.get("service") && service.project === requestedProject)
      ?? services.find((service) => service.project === requestedProject);
    selectedProject = requestedProject;
    selectedService = requestedService.key;
    const requestedAccess = query.get("access");
    selectedAccess = accessLevels.includes(requestedAccess)
      ? requestedAccess
      : firstPopulatedTier(requestedService);
    render();
  })
  .catch((error) => {
    loadError.hidden = false;
    loadError.textContent = `Could not load the API catalog: ${error.message}`;
  });
