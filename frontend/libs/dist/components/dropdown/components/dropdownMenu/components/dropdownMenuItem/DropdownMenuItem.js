"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_ITEM_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuItem = (props) => {
    const { className, inset, variant = "default", ...itemProps } = props;
    return _jsx(DropdownMenuPrimitive.Item, { "data-slot": "dropdown-menu-item", "data-inset": inset, "data-variant": variant, className: cn(DROPDOWN_MENU_ITEM_CLASSES, className), ...itemProps });
};
