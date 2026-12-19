import { useMediaQuery } from "../useMediaQuery/useMediaQuery";
import type { Breakpoint, UseBreakpoint } from "../types/useBreakpoint";
import { BREAKPOINT_QUERY, BREAKPOINT_TYPE } from "../constants/breakpoint.type";

export const useBreakpoint: UseBreakpoint = (): Breakpoint => {
  const isLarge = useMediaQuery(BREAKPOINT_QUERY.LARGE);
  const isDesktop = useMediaQuery(BREAKPOINT_QUERY.DESKTOP);
  const isTablet = useMediaQuery(BREAKPOINT_QUERY.TABLET);
  if (isLarge) return BREAKPOINT_TYPE.LARGE;
  if (isDesktop) return BREAKPOINT_TYPE.DESKTOP;
  if (isTablet) return BREAKPOINT_TYPE.TABLET;
  return BREAKPOINT_TYPE.MOBILE;
};
