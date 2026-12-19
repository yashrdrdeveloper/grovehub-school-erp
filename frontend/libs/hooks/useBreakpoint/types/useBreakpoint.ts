import type { BreakpointType } from "../constants/types/useBreakpoint.config.types";

export type Breakpoint = BreakpointType;
export type UseBreakpoint = () => Breakpoint;
