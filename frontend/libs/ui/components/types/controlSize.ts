export const CONTROL_SIZE = {
  SM: "sm",
  MD: "md",
  LG: "lg",
  XL: "xl",
} as const;

export type ControlSize = (typeof CONTROL_SIZE)[keyof typeof CONTROL_SIZE];
