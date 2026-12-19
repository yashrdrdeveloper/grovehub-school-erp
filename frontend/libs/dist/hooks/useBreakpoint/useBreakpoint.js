import { useSyncExternalStore } from "react";
import { getBreakpointSnapshot } from "./helpers/useBreakpoint.getSnapshot";
import { subscribeToViewport } from "./helpers/useBreakpoint.subscribeToViewport";
export const useBreakpoint = () => useSyncExternalStore(subscribeToViewport, getBreakpointSnapshot, getBreakpointSnapshot);
