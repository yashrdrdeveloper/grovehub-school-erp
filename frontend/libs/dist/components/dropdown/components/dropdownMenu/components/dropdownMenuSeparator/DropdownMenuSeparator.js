"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SEPARATOR_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuSeparator = (props) => {
    const { className, ...elementProps } = props;
    return _jsx(DropdownMenuPrimitive.Separator, { "data-slot": "dropdown-menu-separator", className: cn(DROPDOWN_MENU_SEPARATOR_CLASSES, className), ...elementProps });
};
