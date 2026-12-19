import _defaultTo from "lodash/defaultTo";
import _filter from "lodash/filter";
import _gt from "lodash/gt";
import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import _join from "lodash/join";
import type { FormFieldControlInputProps } from "../types/formFieldControl.props";
import type { MakeChildProps } from "./types/formFieldControl.childProps";

const hasText = (value: string | undefined): value is string => {
  if (_isUndefined(value)) {
    return false;
  }

  return _gt(value.length, 0);
};

const isInvalid = (fieldHasError: boolean, childInvalid: boolean | undefined, ariaInvalid: FormFieldControlInputProps["aria-invalid"]): boolean => {
  return (
    fieldHasError ||
    _isEqual(childInvalid, true) ||
    _isEqual(ariaInvalid, true) ||
    _isEqual(ariaInvalid, "true")
  );
};

export const makeChildProps: MakeChildProps = (field, childProps) => {
  const describedByValues = _filter(
    [childProps["aria-describedby"], field.descriptionId, field.errorId],
    hasText,
  );
  const describedBy = _join(describedByValues, " ");
  const invalid = isInvalid(field.hasError, childProps.invalid, childProps["aria-invalid"]);

  return {
    id: field.id,
    required: _defaultTo(field.required || childProps.required, false),
    invalid,
    "aria-invalid": invalid || childProps["aria-invalid"],
    "aria-describedby": describedBy,
  };
};
