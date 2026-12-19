import type { FixedDevice } from "../../../constants/types/device";

export interface DevicePreviewProps {
  compact?: boolean;
  entryId: string;
  device: FixedDevice;
  version: number;
  theme: "light" | "dark";
}
