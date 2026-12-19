import type { DatePickerDeviceConfig } from "./types/datePicker.deviceConfig";

export const DATE_PICKER_LARGE_CONFIG: DatePickerDeviceConfig = {
  contentAlignOffset: -63,
  contentClassName:
    "max-h-[min(80dvh,46rem)] w-full min-w-0 overflow-y-auto p-0 !px-0",
  rangeSurfaceClassName:
    "w-[min(48rem,calc(100vw-3rem))] min-w-0 max-w-[calc(100vw-3rem)] !p-0",
  surfaceClassName:
    "w-[min(24rem,calc(100vw-2rem))] min-w-0 max-w-[calc(100vw-2rem)] !p-0",
  triggerClassName: "cursor-pointer",
  monthsVisible: 2,
  presetsCollapsible: false,
};
