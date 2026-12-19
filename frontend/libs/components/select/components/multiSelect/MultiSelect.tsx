import type React from "react";

import { SelectFormValue } from "../selectFormValue";
import { SelectTemplate } from "../../templates/selectTemplate";

import {
  getSelectModeTemplateProps,
  useSelectOpenState,
} from "../selectModeRenderer";
import { useMultiSelectValues } from "./hooks/useMultiSelectValues";
import { getMultiSelectLabels } from "./helpers/multiSelect.labels";
import type { MultiSelectProps } from "./types/multiSelect.props";

export const MultiSelect = <TData, TValue>(
  props: MultiSelectProps<TData, TValue>,
): React.JSX.Element => {
  const {
    name,
    onOpenChange,
    onValueChange,
    options,
    selectedOptions = [],
    value = [],
  } = props;

  const { open, onOpenChange: setOpen } = useSelectOpenState(onOpenChange);

  const { displayOptions, onSelect } = useMultiSelectValues({
    onValueChange,
    options,
    selectedOptions,
    value,
  });

  const displayValue = getMultiSelectLabels(displayOptions, value);

  const templateProps = getSelectModeTemplateProps(props, {
    displayValue,
    onOpenChange: setOpen,
    onSelect,
    open,
    selectedValues: value,
  });

  return (
    <>
      <SelectTemplate {...templateProps} />
      <SelectFormValue name={name} values={value} />
    </>
  );
};
