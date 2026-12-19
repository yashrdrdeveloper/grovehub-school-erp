"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { CheckIcon } from "lucide-react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_CHECK_ITEM_CLASSES, DROPDOWN_MENU_ITEM_INDICATOR_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuCheckboxItemProps } from "./types/dropdownMenuCheckboxItem.props";

export const DropdownMenuCheckboxItem = (props: DropdownMenuCheckboxItemProps): React.JSX.Element => {
  const { children, className, inset, ...itemProps } = props;
  return (
    <DropdownMenuPrimitive.CheckboxItem data-slot="dropdown-menu-checkbox-item" data-inset={inset} className={cn(DROPDOWN_MENU_CHECK_ITEM_CLASSES, className)} {...itemProps}>
      <span className={DROPDOWN_MENU_ITEM_INDICATOR_CLASSES} data-slot="dropdown-menu-checkbox-item-indicator">
        <DropdownMenuPrimitive.ItemIndicator><CheckIcon /></DropdownMenuPrimitive.ItemIndicator>
      </span>
      {children}
    </DropdownMenuPrimitive.CheckboxItem>
  );
};
