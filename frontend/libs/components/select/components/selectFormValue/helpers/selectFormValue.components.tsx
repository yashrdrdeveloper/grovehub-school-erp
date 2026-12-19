import type React from "react";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _toString from "lodash/toString";
import { SELECT_FORM_VALUE_INPUT_TYPE } from "../../../constants/select.accessibility";
import type {
  RenderSelectFormValueItem,
  RenderSelectFormValueItems,
} from "./types/selectFormValue.components";

export const renderSelectFormValueItem: RenderSelectFormValueItem = (
  name,
  value,
  index,
) => {
  const formValue = _toString(value);
  const key = `${name}-${index}`;

  return (
    <input
      key={key}
      name={name}
      type={SELECT_FORM_VALUE_INPUT_TYPE}
      value={formValue}
    />
  );
};

export const renderSelectFormValueItems: RenderSelectFormValueItems = (
  name: string,
  values: readonly unknown[],
): React.ReactNode[] => {
  const renderItem = _partial(renderSelectFormValueItem, name);
  return _map(values, renderItem);
};
