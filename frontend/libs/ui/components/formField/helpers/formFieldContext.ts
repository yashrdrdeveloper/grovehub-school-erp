import { createContext } from "react";

export interface FormFieldContextValue {
  id: string;
  descriptionId: string;
  errorId: string;
  required: boolean;
  hasError: boolean;
}

export const FormFieldContext = createContext<FormFieldContextValue | null>(null);
