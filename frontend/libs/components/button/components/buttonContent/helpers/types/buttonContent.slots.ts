import type React from "react";
import type { ButtonIconPosition } from "../../../../constants/types/button.iconPosition";
import type { ButtonContentSlot } from "../../../../constants/types/button.contentSlot";

export type GetButtonContentSlot = (
  content: React.ReactNode,
  iconPosition: ButtonIconPosition,
  slot: ButtonContentSlot,
) => React.ReactNode;
