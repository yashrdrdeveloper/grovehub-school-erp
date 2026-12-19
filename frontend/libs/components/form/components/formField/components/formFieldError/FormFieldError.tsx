import type React from "react";
import { TEXT_TONE, Text } from "../../../../../text";
import { FORM_FIELD_ERROR_CLASSES } from "./styles/formFieldError.classes";
import type { FormFieldErrorProps } from "./types/formFieldError.props";

export const FormFieldError: React.FC<FormFieldErrorProps> = (props) => {
  const { children, id } = props;

  return (
    <Text className={FORM_FIELD_ERROR_CLASSES} id={id} role="alert" tone={TEXT_TONE.PRIMARY}>
      {children}
    </Text>
  );
};
