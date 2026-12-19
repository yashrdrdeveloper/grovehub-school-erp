import type { GetMediaQuerySnapshot } from "./types/useMediaQuery.getSnapshot";

export const getMediaQuerySnapshot: GetMediaQuerySnapshot = (query) => {
  return typeof window !== "undefined" && Boolean(window.matchMedia?.(query).matches);
};
