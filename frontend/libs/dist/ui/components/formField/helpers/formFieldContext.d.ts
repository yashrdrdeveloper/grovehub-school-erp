export interface FormFieldContextValue {
    id: string;
    descriptionId: string;
    errorId: string;
    required: boolean;
    hasError: boolean;
}
export declare const FormFieldContext: import("react").Context<FormFieldContextValue | null>;
