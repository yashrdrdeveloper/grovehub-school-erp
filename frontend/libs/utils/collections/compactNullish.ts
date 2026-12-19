import filter from "lodash/filter";
import { isDefined } from "../predicates/isDefined";
import type { CompactNullish } from "./types/compactNullish";

export const compactNullish: CompactNullish = <Value>(items: readonly (Value | null | undefined)[]): Value[] => {
  return filter(items, isDefined);
};
