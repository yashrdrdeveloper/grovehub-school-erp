export const BREAKPOINT_TYPE = {
  MOBILE: "mobile",
  TABLET: "tablet",
  DESKTOP: "desktop",
  LARGE: "large",
} as const;

export const BREAKPOINT_QUERY = {
  TABLET: "(min-width: 48rem)",
  DESKTOP: "(min-width: 64rem)",
  LARGE: "(min-width: 96rem)",
} as const;
