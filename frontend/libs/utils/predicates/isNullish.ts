import type { IsNullish } from "./types/isNullish";

export const isNullish: IsNullish = (value): value is null | undefined => {
  return value === null || value === undefined;
};
