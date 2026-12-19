import { cloneElement } from "react";
import type React from "react";
import { makeChildProps } from "./helpers/formFieldControl.childProps";
import type { FormFieldControlProps } from "./types/formFieldControl.props";

export const FormFieldControl: React.FC<FormFieldControlProps> = (props) => {
  const { children, ...fieldState } = props;

  return cloneElement(children, makeChildProps(fieldState, children.props));
};
