import _compact from "lodash/compact";
import _find from "lodash/find";
import _isEqual from "lodash/isEqual";
import _join from "lodash/join";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _isUndefined from "lodash/isUndefined";
import { SELECT_VALUE_SEPARATOR } from "../../../constants/select.text";
import type { SelectOption } from "../../../types/select.props";
import type {
  FindSelectOptionLabel,
  GetMultiSelectLabels,
  SelectOptionMatchesValue,
} from "./types/multiSelect.labels";

export const getMultiSelectLabels: GetMultiSelectLabels = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  selectedValues: readonly TValue[],
) => {
  const getLabelForValue = _partial(
    findSelectOptionLabel<TData, TValue>,
    options,
  );
  const labels = _map(selectedValues, getLabelForValue);
  const selectedLabels = _compact(labels);

  return _join(selectedLabels, SELECT_VALUE_SEPARATOR);
};

const findSelectOptionLabel: FindSelectOptionLabel = <TData, TValue>(
  options: readonly SelectOption<TValue, TData>[],
  value: TValue,
) => {
  const matchesValue = _partial(selectOptionMatchesValue<TData, TValue>, value);
  const selectedOption = _find(options, matchesValue);

  if (_isUndefined(selectedOption)) {
    return undefined;
  }

  const { label } = selectedOption;
  return label;
};

const selectOptionMatchesValue: SelectOptionMatchesValue = <TData, TValue>(
  value: TValue,
  option: SelectOption<TValue, TData>,
) => {
  const { value: optionValue } = option;
  return _isEqual(value, optionValue);
};
