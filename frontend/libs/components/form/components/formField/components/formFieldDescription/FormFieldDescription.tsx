import type React from "react";
import { TEXT_TONE, Text } from "../../../../../text";
import type { FormFieldDescriptionProps } from "./types/formFieldDescription.props";

export const FormFieldDescription: React.FC<FormFieldDescriptionProps> = (props) => {
  const { children, id } = props;

  return (
    <Text id={id} tone={TEXT_TONE.MUTE}>
      {children}
    </Text>
  );
};
