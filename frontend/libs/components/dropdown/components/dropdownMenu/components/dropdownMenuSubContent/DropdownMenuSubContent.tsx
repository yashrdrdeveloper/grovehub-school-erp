"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SUB_CONTENT_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuSubContentProps } from "./types/dropdownMenuSubContent.props";

export const DropdownMenuSubContent = (props: DropdownMenuSubContentProps): React.JSX.Element => {
  const { className, ...elementProps } = props;
  return <DropdownMenuPrimitive.SubContent data-slot="dropdown-menu-sub-content" className={cn(DROPDOWN_MENU_SUB_CONTENT_CLASSES, className)} {...elementProps} />;
};
