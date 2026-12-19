"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { CheckIcon } from "lucide-react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_CHECK_ITEM_CLASSES, DROPDOWN_MENU_ITEM_INDICATOR_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuRadioItemProps } from "./types/dropdownMenuRadioItem.props";

export const DropdownMenuRadioItem = (props: DropdownMenuRadioItemProps): React.JSX.Element => {
  const { children, className, inset, ...itemProps } = props;
  return (
    <DropdownMenuPrimitive.RadioItem data-slot="dropdown-menu-radio-item" data-inset={inset} className={cn(DROPDOWN_MENU_CHECK_ITEM_CLASSES, className)} {...itemProps}>
      <span className={DROPDOWN_MENU_ITEM_INDICATOR_CLASSES} data-slot="dropdown-menu-radio-item-indicator">
        <DropdownMenuPrimitive.ItemIndicator><CheckIcon /></DropdownMenuPrimitive.ItemIndicator>
      </span>
      {children}
    </DropdownMenuPrimitive.RadioItem>
  );
};
