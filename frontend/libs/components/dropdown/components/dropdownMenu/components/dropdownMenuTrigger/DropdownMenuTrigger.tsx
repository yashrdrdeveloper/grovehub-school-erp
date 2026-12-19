"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuTriggerProps } from "./types/dropdownMenuTrigger.props";

export const DropdownMenuTrigger = (props: DropdownMenuTriggerProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.Trigger data-slot="dropdown-menu-trigger" {...props} />;
};
