"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuPortalProps } from "./types/dropdownMenuPortal.props";

export const DropdownMenuPortal = (props: DropdownMenuPortalProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.Portal data-slot="dropdown-menu-portal" {...props} />;
};
