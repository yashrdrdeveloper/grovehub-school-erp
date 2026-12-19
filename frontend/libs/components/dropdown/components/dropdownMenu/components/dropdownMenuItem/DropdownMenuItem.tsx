"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_ITEM_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuItemProps } from "./types/dropdownMenuItem.props";

export const DropdownMenuItem = (props: DropdownMenuItemProps): React.JSX.Element => {
  const { className, inset, variant = "default", ...itemProps } = props;
  return <DropdownMenuPrimitive.Item data-slot="dropdown-menu-item" data-inset={inset} data-variant={variant} className={cn(DROPDOWN_MENU_ITEM_CLASSES, className)} {...itemProps} />;
};
