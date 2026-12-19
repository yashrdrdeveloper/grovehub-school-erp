import type { DatePickerDeviceConfig } from "./types/datePicker.deviceConfig";

export const DATE_PICKER_TABLET_CONFIG: DatePickerDeviceConfig = {
  contentAlignOffset: -63,
  contentClassName:
    "max-h-[min(80dvh,44rem)] w-full min-w-0 overflow-y-auto p-0 !px-0",
  rangeSurfaceClassName:
    "w-[min(42rem,calc(100vw-2rem))] min-w-0 max-w-[calc(100vw-2rem)]",
  surfaceClassName:
    "w-[min(22rem,calc(100vw-2rem))] min-w-0 max-w-[calc(100vw-2rem)]",
  triggerClassName: "cursor-pointer",
  monthsVisible: 1,
  presetsCollapsible: false,
};
