export const getSidebarCollapsed = (
  collapsed: boolean | undefined,
  defaultCollapsed: boolean,
): boolean => collapsed ?? defaultCollapsed;
