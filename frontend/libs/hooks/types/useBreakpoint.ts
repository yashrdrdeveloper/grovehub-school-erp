import type { BreakpointType } from "../constants/types/breakpoint.type";

export type Breakpoint = BreakpointType;
export type UseBreakpoint = () => Breakpoint;
