import type React from "react";
export interface FormFieldProps {
    label: string;
    children: React.ReactNode;
    description?: string;
    error?: string;
    required?: boolean;
    className?: string;
}
