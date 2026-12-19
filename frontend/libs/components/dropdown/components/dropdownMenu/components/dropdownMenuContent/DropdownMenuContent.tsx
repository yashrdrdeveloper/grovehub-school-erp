"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_CONTENT_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuContentProps } from "./types/dropdownMenuContent.props";

export const DropdownMenuContent = (props: DropdownMenuContentProps): React.JSX.Element => {
  const { align = "start", className, sideOffset = 4, ...contentProps } = props;
  return (
    <DropdownMenuPrimitive.Portal>
      <DropdownMenuPrimitive.Content data-slot="dropdown-menu-content" align={align} sideOffset={sideOffset} className={cn(DROPDOWN_MENU_CONTENT_CLASSES, className)} {...contentProps} />
    </DropdownMenuPrimitive.Portal>
  );
};
