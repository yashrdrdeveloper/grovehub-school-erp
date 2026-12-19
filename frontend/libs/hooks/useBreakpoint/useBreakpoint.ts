import { useSyncExternalStore } from "react";
import { getBreakpointSnapshot } from "./helpers/useBreakpoint.getSnapshot";
import { subscribeToViewport } from "./helpers/useBreakpoint.subscribeToViewport";
import type { Breakpoint, UseBreakpoint } from "./types/useBreakpoint";

export const useBreakpoint: UseBreakpoint = (): Breakpoint =>
  useSyncExternalStore(subscribeToViewport, getBreakpointSnapshot, getBreakpointSnapshot);
