import forEach from "lodash/forEach";
import type { SubscribeToViewport } from "./types/useBreakpoint.subscribeToViewport";

const listeners = new Set<() => void>();

const notifyListeners = (): void => {
  forEach([...listeners], notifyListener);
};

const notifyListener = (listener: () => void): void => {
  listener();
};

export const subscribeToViewport: SubscribeToViewport = (listener) => {
  if (typeof window === "undefined") return () => undefined;
  listeners.add(listener);
  if (listeners.size === 1) window.addEventListener("resize", notifyListeners);

  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) window.removeEventListener("resize", notifyListeners);
  };
};
