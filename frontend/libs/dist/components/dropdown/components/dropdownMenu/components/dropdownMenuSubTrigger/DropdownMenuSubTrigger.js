"use client";
import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { ChevronRightIcon } from "lucide-react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SUB_TRIGGER_CLASSES, DROPDOWN_MENU_SUB_INDICATOR_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuSubTrigger = (props) => {
    const { children, className, inset, ...triggerProps } = props;
    return (_jsxs(DropdownMenuPrimitive.SubTrigger, { "data-slot": "dropdown-menu-sub-trigger", "data-inset": inset, className: cn(DROPDOWN_MENU_SUB_TRIGGER_CLASSES, className), ...triggerProps, children: [children, _jsx(ChevronRightIcon, { className: DROPDOWN_MENU_SUB_INDICATOR_CLASSES })] }));
};
