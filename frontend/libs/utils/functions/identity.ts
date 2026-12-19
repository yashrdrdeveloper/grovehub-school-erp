import type { Identity } from "./types/identity";

export const identity: Identity = <Value>(value: Value): Value => value;
