import type React from "react";
import type { FormFieldControlInputProps } from "../components/formFieldControl/types/formFieldControl.props";
export interface FormFieldProps {
    label: string;
    children: React.ReactElement<FormFieldControlInputProps>;
    description?: string;
    error?: string;
    required?: boolean;
    className?: string;
}
