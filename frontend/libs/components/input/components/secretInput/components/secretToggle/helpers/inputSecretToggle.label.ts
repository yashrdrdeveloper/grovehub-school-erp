import {
  INPUT_HIDE_SECRET_LABEL,
  INPUT_SHOW_SECRET_LABEL,
} from "../../../../../constants/input.text";
import type { GetInputSecretToggleLabel } from "./types/inputSecretToggle.label";

export const getInputSecretToggleLabel: GetInputSecretToggleLabel = (
  visible,
) => {
  if (visible) {
    return INPUT_HIDE_SECRET_LABEL;
  }

  return INPUT_SHOW_SECRET_LABEL;
};
