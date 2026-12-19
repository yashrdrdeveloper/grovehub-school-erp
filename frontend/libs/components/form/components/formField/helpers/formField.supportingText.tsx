import { FormFieldDescription } from "../components/formFieldDescription";
import { FormFieldError } from "../components/formFieldError";
import type { GetFormFieldSupportingTextConfig } from "./types/formField.supportingText";

export const getFormFieldSupportingTextConfig: GetFormFieldSupportingTextConfig = (props) => {
  const { description, error, id } = props;

  if (error) {
    const errorId = `${id}-error`;

    return {
      descriptionId: "",
      errorId,
      content: <FormFieldError id={errorId}>{error}</FormFieldError>,
    };
  }

  if (description) {
    const descriptionId = `${id}-description`;

    return {
      descriptionId,
      errorId: "",
      content: <FormFieldDescription id={descriptionId}>{description}</FormFieldDescription>,
    };
  }

  return { descriptionId: "", errorId: "", content: null };
};
