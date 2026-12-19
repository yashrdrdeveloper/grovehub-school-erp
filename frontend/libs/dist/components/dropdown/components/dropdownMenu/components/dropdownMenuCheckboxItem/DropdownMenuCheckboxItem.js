"use client";
import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
import { CheckIcon } from "lucide-react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_CHECK_ITEM_CLASSES, DROPDOWN_MENU_ITEM_INDICATOR_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuCheckboxItem = (props) => {
    const { children, className, inset, ...itemProps } = props;
    return (_jsxs(DropdownMenuPrimitive.CheckboxItem, { "data-slot": "dropdown-menu-checkbox-item", "data-inset": inset, className: cn(DROPDOWN_MENU_CHECK_ITEM_CLASSES, className), ...itemProps, children: [_jsx("span", { className: DROPDOWN_MENU_ITEM_INDICATOR_CLASSES, "data-slot": "dropdown-menu-checkbox-item-indicator", children: _jsx(DropdownMenuPrimitive.ItemIndicator, { children: _jsx(CheckIcon, {}) }) }), children] }));
};
