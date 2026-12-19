"use client";

import type React from "react";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import type { DropdownMenuRadioGroupProps } from "./types/dropdownMenuRadioGroup.props";

export const DropdownMenuRadioGroup = (props: DropdownMenuRadioGroupProps): React.JSX.Element => {
  return <DropdownMenuPrimitive.RadioGroup data-slot="dropdown-menu-radio-group" {...props} />;
};
