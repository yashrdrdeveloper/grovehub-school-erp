"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuSubProps } from "./types/dropdownMenuSub.props";

export const DropdownMenuSub = (props: DropdownMenuSubProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.Sub data-slot="dropdown-menu-sub" {...props} />;
};
