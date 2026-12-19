import filter from "lodash/filter";
import { isDefined } from "../predicates/isDefined";
export const compactNullish = (items) => {
    return filter(items, isDefined);
};
