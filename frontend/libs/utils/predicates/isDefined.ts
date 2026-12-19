import type { IsDefined } from "./types/isDefined";

export const isDefined: IsDefined = <Value>(value: Value | null | undefined): value is Value => {
  return value !== null && value !== undefined;
};
