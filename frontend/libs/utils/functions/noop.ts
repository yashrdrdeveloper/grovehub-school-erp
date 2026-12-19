import type { Noop } from "./types/noop";

export const noop: Noop = (): void => undefined;
