"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuGroupProps } from "./types/dropdownMenuGroup.props";

export const DropdownMenuGroup = (props: DropdownMenuGroupProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.Group data-slot="dropdown-menu-group" {...props} />;
};
