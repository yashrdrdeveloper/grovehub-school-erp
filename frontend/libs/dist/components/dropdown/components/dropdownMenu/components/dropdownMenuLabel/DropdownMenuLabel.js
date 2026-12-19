"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_LABEL_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuLabel = (props) => {
    const { className, ...elementProps } = props;
    return _jsx(DropdownMenuPrimitive.Label, { "data-slot": "dropdown-menu-label", className: cn(DROPDOWN_MENU_LABEL_CLASSES, className), ...elementProps });
};
