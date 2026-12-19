import type React from "react";
export interface FormFieldSupportingTextProps {
    description: string | undefined;
    error: string | undefined;
    id: string;
}
export interface FormFieldSupportingTextConfig {
    descriptionId: string;
    errorId: string;
    content: React.ReactNode;
}
export type GetFormFieldSupportingTextConfig = (props: FormFieldSupportingTextProps) => FormFieldSupportingTextConfig;
