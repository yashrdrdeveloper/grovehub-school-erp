import { useCallback, useState } from "react";
import _unionBy from "lodash/unionBy";
import { MULTI_SELECT_OPTION_VALUE_KEY } from "./constants/multiSelectValues.key";
import {
  getMultiSelectNextValues,
  isMultiSelectValueSelected,
} from "./helpers/multiSelectValues.selection";
import type { UseMultiSelectValues } from "./types/useMultiSelectValues.props";

export const useMultiSelectValues: UseMultiSelectValues = (input) => {
  const { onValueChange, options, selectedOptions, value } = input;
  const [knownOptions, setKnownOptions] = useState<typeof options>([]);

  const displayOptions = _unionBy(
    options,
    selectedOptions,
    knownOptions,
    MULTI_SELECT_OPTION_VALUE_KEY
  );

  const onSelect = useCallback(
    (option: typeof options[number]): void => {
      const { value: optionValue } = option;
      setKnownOptions((currentOptions) =>
        _unionBy(currentOptions, [option], MULTI_SELECT_OPTION_VALUE_KEY)
      );
      const isSelected = isMultiSelectValueSelected(value, optionValue);
      const nextValues = getMultiSelectNextValues(
        value,
        optionValue,
        isSelected
      );
      onValueChange(nextValues, option);
    },
    [onValueChange, value]
  );

  return { displayOptions, onSelect };
};
