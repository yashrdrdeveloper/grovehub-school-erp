import type { DatePickerDeviceConfig } from "./types/datePicker.deviceConfig";

export const DATE_PICKER_MOBILE_CONFIG: DatePickerDeviceConfig = {
  contentAlignOffset: 0,
  contentClassName:
    "max-h-[min(86dvh,46rem)] w-full min-w-0 overflow-y-auto overscroll-contain p-3 px-0 sm:px-0 lg:px-0 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden",
  rangeSurfaceClassName: "w-screen min-w-0 max-w-none",
  surfaceClassName: "w-screen min-w-0 max-w-none",
  triggerClassName: "cursor-pointer",
  monthsVisible: 1,
  presetsCollapsible: true,
};
