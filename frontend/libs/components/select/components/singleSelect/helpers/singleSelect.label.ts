import _find from "lodash/find";
import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import _partial from "lodash/partial";
import { SELECT_EMPTY_DISPLAY_VALUE } from "../../../constants/select.text";
import type { SelectOption } from "../../../types/select.props";
import type {
  GetSingleSelectLabel,
  SelectOptionMatchesValue,
} from "./types/singleSelect.label";

export const getSingleSelectLabel: GetSingleSelectLabel = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  value: TValue | undefined,
) => {
  const matchesValue = _partial(selectOptionMatchesValue<TData, TValue>, value);
  const selectedOption = _find(options, matchesValue);

  if (_isUndefined(selectedOption)) {
    return SELECT_EMPTY_DISPLAY_VALUE;
  }

  return selectedOption.label;
};

const selectOptionMatchesValue: SelectOptionMatchesValue = <TData, TValue>(
  value: TValue | undefined,
  option: SelectOption<TValue, TData>,
) => {
  const { value: optionValue } = option;
  return _isEqual(value, optionValue);
};
