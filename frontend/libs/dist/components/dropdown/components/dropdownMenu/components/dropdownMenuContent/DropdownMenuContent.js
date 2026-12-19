"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_CONTENT_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuContent = (props) => {
    const { align = "start", className, sideOffset = 4, ...contentProps } = props;
    return (_jsx(DropdownMenuPrimitive.Portal, { children: _jsx(DropdownMenuPrimitive.Content, { "data-slot": "dropdown-menu-content", align: align, sideOffset: sideOffset, className: cn(DROPDOWN_MENU_CONTENT_CLASSES, className), ...contentProps }) }));
};
