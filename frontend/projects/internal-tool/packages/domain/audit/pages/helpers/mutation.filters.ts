export function validScopeId(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/.test(value)
    && value !== '00000000-0000-0000-0000-000000000000';
}

export function buildReceiptFilters(projectId: string, tenantId: string, operation: string): Record<string, string> | null {
  if (!validScopeId(projectId) || !validScopeId(tenantId) || operation.trim() !== operation
      || new TextEncoder().encode(operation).length > 128 || /[\x00\r\n\t]/.test(operation)) return null;
  return { projectId, tenantId, ...(operation && { operation }) };
}
