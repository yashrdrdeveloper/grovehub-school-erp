import type { CONTROL_SIZE } from "../controlSize";

export type ControlSize = (typeof CONTROL_SIZE)[keyof typeof CONTROL_SIZE];
