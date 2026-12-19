import type React from "react";
export interface FormFieldControlInputProps extends React.HTMLAttributes<HTMLElement> {
    required?: boolean;
    invalid?: boolean;
}
export interface FormFieldControlState {
    id: string;
    descriptionId: string;
    errorId: string;
    required: boolean;
    hasError: boolean;
}
export interface FormFieldControlProps extends FormFieldControlState {
    children: React.ReactElement<FormFieldControlInputProps>;
}
