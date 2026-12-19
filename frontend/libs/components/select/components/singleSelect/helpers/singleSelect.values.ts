import _castArray from "lodash/castArray";
import _isUndefined from "lodash/isUndefined";
import type { GetSingleSelectValues } from "./types/singleSelect.values";

export const getSingleSelectValues: GetSingleSelectValues = <TValue>(
  value: TValue | undefined,
) => {
  if (_isUndefined(value)) {
    return [];
  }

  return _castArray(value);
};
