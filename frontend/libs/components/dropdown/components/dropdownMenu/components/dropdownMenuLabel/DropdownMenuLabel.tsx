"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_LABEL_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuLabelProps } from "./types/dropdownMenuLabel.props";

export const DropdownMenuLabel = (props: DropdownMenuLabelProps): React.JSX.Element => {
  const { className, ...elementProps } = props;
  return <DropdownMenuPrimitive.Label data-slot="dropdown-menu-label" className={cn(DROPDOWN_MENU_LABEL_CLASSES, className)} {...elementProps} />;
};
