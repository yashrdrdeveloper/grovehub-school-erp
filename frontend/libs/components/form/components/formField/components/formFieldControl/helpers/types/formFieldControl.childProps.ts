import type { FormFieldControlInputProps, FormFieldControlState } from "../../types/formFieldControl.props";

export type MakeChildProps = (
  field: FormFieldControlState,
  childProps: FormFieldControlInputProps,
) => Pick<FormFieldControlInputProps, "id" | "required" | "invalid" | "aria-invalid" | "aria-describedby">;
