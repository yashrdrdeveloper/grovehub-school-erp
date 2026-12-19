"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SEPARATOR_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuSeparatorProps } from "./types/dropdownMenuSeparator.props";

export const DropdownMenuSeparator = (props: DropdownMenuSeparatorProps): React.JSX.Element => {
  const { className, ...elementProps } = props;
  return <DropdownMenuPrimitive.Separator data-slot="dropdown-menu-separator" className={cn(DROPDOWN_MENU_SEPARATOR_CLASSES, className)} {...elementProps} />;
};
