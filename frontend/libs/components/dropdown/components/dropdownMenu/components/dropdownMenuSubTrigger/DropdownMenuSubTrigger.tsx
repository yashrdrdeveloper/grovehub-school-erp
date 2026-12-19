"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { ChevronRightIcon } from "lucide-react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SUB_TRIGGER_CLASSES, DROPDOWN_MENU_SUB_INDICATOR_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuSubTriggerProps } from "./types/dropdownMenuSubTrigger.props";

export const DropdownMenuSubTrigger = (props: DropdownMenuSubTriggerProps): React.JSX.Element => {
  const { children, className, inset, ...triggerProps } = props;
  return (
    <DropdownMenuPrimitive.SubTrigger data-slot="dropdown-menu-sub-trigger" data-inset={inset} className={cn(DROPDOWN_MENU_SUB_TRIGGER_CLASSES, className)} {...triggerProps}>
      {children}<ChevronRightIcon className={DROPDOWN_MENU_SUB_INDICATOR_CLASSES} />
    </DropdownMenuPrimitive.SubTrigger>
  );
};
