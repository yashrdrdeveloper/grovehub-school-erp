import type { Device } from "../../../constants/types/device";

export interface DeviceSelectorProps {
  value: Device;
  onChange: (device: Device) => void;
}
