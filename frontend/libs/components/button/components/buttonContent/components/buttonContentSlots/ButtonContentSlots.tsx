import type React from "react";
import { getButtonContentSlot } from "../../helpers/buttonContent.slots";
import { BUTTON_ICON_POSITION } from "../../../../constants/button.iconPosition";
import { BUTTON_CONTENT_SLOT } from "../../../../constants/button.contentSlot";
import type { ButtonContentSlotsProps } from "./types/buttonContentSlots.props";

export const ButtonContentSlots: React.FC<ButtonContentSlotsProps> = (
  props,
) => {
  const { children, labelClassName, prefix, suffix } = props;

  return (
    <>
      {getButtonContentSlot(
        prefix,
        BUTTON_ICON_POSITION.INLINE_START,
        BUTTON_CONTENT_SLOT.PREFIX,
      )}
      <span className={labelClassName} data-slot={BUTTON_CONTENT_SLOT.LABEL}>
        {children}
      </span>
      {getButtonContentSlot(
        suffix,
        BUTTON_ICON_POSITION.INLINE_END,
        BUTTON_CONTENT_SLOT.SUFFIX,
      )}
    </>
  );
};
