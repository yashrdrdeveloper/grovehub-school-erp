import { useState } from "react";
import _unionBy from "lodash/unionBy";
import type { UseSingleSelectValues } from "./types/useSingleSelectValues.props";

export const useSingleSelectValues: UseSingleSelectValues = (input) => {
  const { onValueChange, options, selectedOptions } = input;
  const [knownOptions, setKnownOptions] = useState<typeof options>([]);
  
  const displayOptions = _unionBy(
    options,
    selectedOptions,
    knownOptions,
    "value",
  );

  const onSelect = (option: (typeof options)[number]): void => {
    const { value } = option;
    setKnownOptions(_unionBy(knownOptions, [option], "value"));
    onValueChange(value, option);
  };

  return { displayOptions, onSelect };
};
