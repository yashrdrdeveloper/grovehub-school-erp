"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuProps } from "./types/dropdownMenu.props";

export const DropdownMenu = (props: DropdownMenuProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.Root data-slot="dropdown-menu" {...props} />;
};
