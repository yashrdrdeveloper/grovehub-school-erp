import type { DEVICE } from "../device";

export type Device = (typeof DEVICE)[keyof typeof DEVICE];

export type FixedDevice = Exclude<Device, typeof DEVICE.RESPONSIVE>;
