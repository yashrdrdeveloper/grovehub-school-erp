import type React from "react";
import { SELECT_TYPE } from "../../constants/select.type";
import { MultiSelect } from "../multiSelect";
import { SingleSelect } from "../singleSelect";
import type { SelectModeRendererProps } from "./types/selectModeRenderer.props";

export const SelectModeRenderer = <TData, TValue>(
  props: SelectModeRendererProps<TData, TValue>,
): React.JSX.Element => {
  const { type } = props;

  if (type === SELECT_TYPE.MULTI_SELECT) {
    return <MultiSelect {...props} />;
  }

  return <SingleSelect {...props} />;
};
