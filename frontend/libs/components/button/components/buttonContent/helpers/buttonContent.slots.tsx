import _isNil from "lodash/isNil";
import { BUTTON_CONTENT_SLOT_CLASSES } from "../styles/buttonContent.classes";
import type { GetButtonContentSlot } from "./types/buttonContent.slots";

export const getButtonContentSlot: GetButtonContentSlot = (
  content,
  iconPosition,
  slot,
) => {
  if (_isNil(content)) {
    return null;
  }

  return (
    <span
      className={BUTTON_CONTENT_SLOT_CLASSES}
      data-icon={iconPosition}
      data-slot={slot}
    >
      {content}
    </span>
  );
};
