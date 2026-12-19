import _isUndefined from "lodash/isUndefined";
import type React from "react";
import { renderSelectFormValueItems } from "./helpers/selectFormValue.components";
import type { SelectFormValueProps } from "./types/selectFormValue.props";

export const SelectFormValue: React.FC<SelectFormValueProps> = (props) => {
  const { name, values } = props;

  if (_isUndefined(name)) {
    return null;
  }

  return <>{renderSelectFormValueItems(name, values)}</>;
};
