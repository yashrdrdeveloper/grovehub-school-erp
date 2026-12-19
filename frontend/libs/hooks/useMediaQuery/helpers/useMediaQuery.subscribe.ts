import type { SubscribeToMediaQuery } from "./types/useMediaQuery.subscribe";

export const subscribeToMediaQuery: SubscribeToMediaQuery = (query, listener) => {
  if (typeof window === "undefined" || !window.matchMedia) return () => undefined;

  const mediaQuery = window.matchMedia(query);
  mediaQuery.addEventListener("change", listener);
  return () => mediaQuery.removeEventListener("change", listener);
};
