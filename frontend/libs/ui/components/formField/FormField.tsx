import { useId } from "react";
import type React from "react";
import { Label } from "../label/Label";
import { CONTAINER_TYPE, Container } from "../container";
import { TEXT_TONE, Text } from "../text";
import { FormFieldContext } from "./helpers/formFieldContext";
import type { FormFieldProps } from "./types/formField.props";
import { FORM_FIELD_ERROR_CLASSES, FORM_FIELD_REQUIRED_MARKER_CLASSES } from "./styles/formField.classes";

export const FormField = (props: FormFieldProps): React.JSX.Element => {
  const { children, className, description, error, label, required = false } = props;
  const id = useId();
  const context = { id, descriptionId: `${id}-description`, errorId: `${id}-error`, required, hasError: Boolean(error) };
  let requiredMarker: React.ReactNode;
  let supportingText: React.ReactNode;
  if (required) requiredMarker = <span aria-hidden="true" className={FORM_FIELD_REQUIRED_MARKER_CLASSES}> *</span>;
  if (error) supportingText = <FormFieldError id={context.errorId}>{error}</FormFieldError>;
  else if (description) supportingText = <FormFieldDescription id={context.descriptionId}>{description}</FormFieldDescription>;
  return (
    <FormFieldContext.Provider value={context}>
      <Container className={className} gap="xs" type={CONTAINER_TYPE.STACK}>
        <Label htmlFor={id}>{label}{requiredMarker}</Label>
        {children}
        {supportingText}
      </Container>
    </FormFieldContext.Provider>
  );
};

const FormFieldError: React.FC<{ children: React.ReactNode; id: string }> = (props) => {
  const { children, id } = props;
  return <Text id={id} role="alert" tone={TEXT_TONE.PRIMARY} className={FORM_FIELD_ERROR_CLASSES}>{children}</Text>;
};

const FormFieldDescription: React.FC<{ children: React.ReactNode; id: string }> = (props) => {
  const { children, id } = props;
  return <Text id={id} tone={TEXT_TONE.MUTE}>{children}</Text>;
};
