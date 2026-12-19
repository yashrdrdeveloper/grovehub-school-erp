import _concat from "lodash/concat";
import _isEqual from "lodash/isEqual";
import _partial from "lodash/partial";
import _reject from "lodash/reject";
import _some from "lodash/some";
import type {
  GetMultiSelectNextValues,
  IsMultiSelectValueSelected,
  RemoveMultiSelectValue,
} from "./types/multiSelectValues.selection";

export const isMultiSelectValueSelected: IsMultiSelectValueSelected = <TValue>(
  values: readonly TValue[],
  value: TValue,
) => {
  const matchesValue = _partial(_isEqual, value);
  return _some(values, matchesValue);
};

export const getMultiSelectNextValues: GetMultiSelectNextValues = <TValue>(
  values: readonly TValue[],
  value: TValue,
  selected: boolean,
) => {
  if (selected) {
    return removeMultiSelectValue(values, value);
  }

  return _concat(values, value);
};

const removeMultiSelectValue: RemoveMultiSelectValue = <TValue>(
  values: readonly TValue[],
  value: TValue,
) => {
  const matchesValue = _partial(_isEqual, value);
  return _reject(values, matchesValue);
};
