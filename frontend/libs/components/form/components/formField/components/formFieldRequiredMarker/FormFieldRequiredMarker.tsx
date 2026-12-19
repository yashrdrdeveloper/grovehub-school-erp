import type React from "react";
import { FORM_FIELD_REQUIRED_MARKER_CLASSES } from "./styles/formFieldRequiredMarker.classes";
import type { FormFieldRequiredMarkerProps } from "./types/formFieldRequiredMarker.props";

export const FormFieldRequiredMarker: React.FC<FormFieldRequiredMarkerProps> = (props) => {
  const { required } = props;

  if (!required) {
    return null;
  }

  return (
    <span aria-hidden="true" className={FORM_FIELD_REQUIRED_MARKER_CLASSES}>
      {" *"}
    </span>
  );
};
