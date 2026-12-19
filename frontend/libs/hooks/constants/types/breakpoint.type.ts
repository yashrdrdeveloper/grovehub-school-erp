import type { BREAKPOINT_TYPE } from "../breakpoint.type";

export type BreakpointType = (typeof BREAKPOINT_TYPE)[keyof typeof BREAKPOINT_TYPE];
