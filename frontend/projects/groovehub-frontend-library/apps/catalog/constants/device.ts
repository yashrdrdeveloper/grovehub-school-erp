import type { Device } from "./types/device";

export const DEVICE = {
  RESPONSIVE: "responsive",
  MOBILE: "mobile",
  TABLET: "tablet",
  DESKTOP: "desktop",
  LARGE: "large",
} as const;

export const DEVICE_PRESETS = {
  [DEVICE.MOBILE]: { label: "Mobile", width: 390, height: 844 },
  [DEVICE.TABLET]: { label: "Tablet", width: 768, height: 1024 },
  [DEVICE.DESKTOP]: { label: "Desktop", width: 1280, height: 800 },
  [DEVICE.LARGE]: { label: "Large desktop", width: 1920, height: 1080 },
} satisfies Record<Exclude<Device, typeof DEVICE.RESPONSIVE>, { label: string; width: number; height: number }>;

export const DEVICE_SELECTOR_LABEL = {
  [DEVICE.RESPONSIVE]: "Responsive",
  [DEVICE.MOBILE]: "Mobile",
  [DEVICE.TABLET]: "Tablet",
  [DEVICE.DESKTOP]: "Desktop",
  [DEVICE.LARGE]: "Large",
} satisfies Record<Device, string>;
