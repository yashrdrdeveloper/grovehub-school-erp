import { BREAKPOINT_TYPE, BREAKPOINT_WIDTH } from "../constants/useBreakpoint.config";
export const resolveBreakpoint = (width) => {
    if (width >= BREAKPOINT_WIDTH.LARGE)
        return BREAKPOINT_TYPE.LARGE;
    if (width >= BREAKPOINT_WIDTH.DESKTOP)
        return BREAKPOINT_TYPE.DESKTOP;
    if (width >= BREAKPOINT_WIDTH.TABLET)
        return BREAKPOINT_TYPE.TABLET;
    return BREAKPOINT_TYPE.MOBILE;
};
export const getBreakpointSnapshot = () => {
    if (typeof window === "undefined")
        return BREAKPOINT_TYPE.MOBILE;
    return resolveBreakpoint(window.innerWidth);
};
