import type React from "react";
import { SelectFormValue } from "../selectFormValue";
import { SelectTemplate } from "../../templates/selectTemplate";
import {
  getSelectModeTemplateProps,
  useSelectOpenState,
} from "../selectModeRenderer";
import { useSingleSelectValues } from "./hooks/useSingleSelectValues";
import { getSingleSelectLabel } from "./helpers/singleSelect.label";
import { getSingleSelectValues } from "./helpers/singleSelect.values";
import type { SingleSelectProps } from "./types/singleSelect.props";

export const SingleSelect = <TData, TValue>(
  props: SingleSelectProps<TData, TValue>,
): React.JSX.Element => {
  const {
    name,
    onOpenChange,
    onValueChange,
    options,
    selectedOptions = [],
    value,
  } = props;
  const { open, onOpenChange: setOpen } = useSelectOpenState(onOpenChange);
  const { displayOptions, onSelect } = useSingleSelectValues({
    onValueChange,
    options,
    selectedOptions,
  });
  const handleSelect = (option: (typeof displayOptions)[number]): void => {
    onSelect(option);
    setOpen(false);
  };
  const selectedValues = getSingleSelectValues(value);
  const displayValue = getSingleSelectLabel(displayOptions, value);
  const templateProps = getSelectModeTemplateProps(props, {
    displayValue,
    onOpenChange: setOpen,
    onSelect: handleSelect,
    open,
    selectedValues,
  });

  return (
    <>
      <SelectTemplate {...templateProps} />
      <SelectFormValue name={name} values={selectedValues} />
    </>
  );
};
