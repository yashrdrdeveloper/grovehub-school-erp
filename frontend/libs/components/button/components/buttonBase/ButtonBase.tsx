import * as React from "react";
import * as Slot from "@radix-ui/react-slot";

import { cn } from "../../../../utils/cn";

import { BUTTON_BASE_SIZE } from "../../constants/button.baseSize";
import { BUTTON_BASE_VARIANT } from "../../constants/button.baseVariant";
import { BUTTON_DATA_SLOT } from "../../constants/button.dataSlot";
import { BUTTON_BASE_STYLES } from "./styles/buttonBase.styles";
import type { ButtonBaseProps } from "./types/buttonBase.props";

export const ButtonBase = (props: ButtonBaseProps): React.JSX.Element => {
  const {
    asChild = false,
    className,
    size = BUTTON_BASE_SIZE.DEFAULT,
    variant = BUTTON_BASE_VARIANT.DEFAULT,
    ...rest
  } = props;
  const classNames = cn(BUTTON_BASE_STYLES({ variant, size, className }));
  const slotProps = { ...rest, className: classNames };
  const buttonProps = {
    "data-slot": BUTTON_DATA_SLOT,
    "data-variant": variant,
    "data-size": size,
    ...slotProps,
  };

  if (asChild) return <Slot.Root {...slotProps} />;

  return <button {...buttonProps} />;
};
