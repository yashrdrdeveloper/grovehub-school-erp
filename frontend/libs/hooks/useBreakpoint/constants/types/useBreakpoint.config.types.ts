import type { BREAKPOINT_TYPE } from "../useBreakpoint.config";

export type BreakpointType = (typeof BREAKPOINT_TYPE)[keyof typeof BREAKPOINT_TYPE];
