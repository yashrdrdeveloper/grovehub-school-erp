import { useId } from "react";
import type React from "react";
import { CONTAINER_TYPE, Container } from "../../../container";
import { TEXT_AS, TEXT_TONE, Text } from "../../../text";
import { FormFieldControl } from "./components/formFieldControl";
import { FormFieldRequiredMarker } from "./components/formFieldRequiredMarker";
import { getFormFieldSupportingTextConfig } from "./helpers/formField.supportingText";
import { FORM_FIELD_LABEL_CLASSES } from "./styles/formField.classes";
import type { FormFieldProps } from "./types/formField.props";

export const FormField: React.FC<FormFieldProps> = (props) => {
  const { children, className, description, error, label, required = false } = props;
  const id = useId();
  const supportingTextConfig = getFormFieldSupportingTextConfig({ description, error, id });
  const fieldState = {
    id,
    descriptionId: supportingTextConfig.descriptionId,
    errorId: supportingTextConfig.errorId,
    required,
    hasError: Boolean(error),
  };

  return (
    <Container className={className} gap="xs" type={CONTAINER_TYPE.STACK}>
      <Text as={TEXT_AS.LABEL} className={FORM_FIELD_LABEL_CLASSES} htmlFor={id} tone={TEXT_TONE.PRIMARY}>
        {label}
        <FormFieldRequiredMarker required={required} />
      </Text>
      <FormFieldControl {...fieldState}>{children}</FormFieldControl>
      {supportingTextConfig.content}
    </Container>
  );
};
