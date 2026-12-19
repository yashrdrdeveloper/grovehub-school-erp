import { cloneElement } from "react";
import { makeChildProps } from "./helpers/formFieldControl.childProps";
export const FormFieldControl = (props) => {
    const { children, ...fieldState } = props;
    return cloneElement(children, makeChildProps(fieldState, children.props));
};
