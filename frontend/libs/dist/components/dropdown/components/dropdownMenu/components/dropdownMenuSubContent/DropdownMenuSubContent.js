"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SUB_CONTENT_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuSubContent = (props) => {
    const { className, ...elementProps } = props;
    return _jsx(DropdownMenuPrimitive.SubContent, { "data-slot": "dropdown-menu-sub-content", className: cn(DROPDOWN_MENU_SUB_CONTENT_CLASSES, className), ...elementProps });
};
