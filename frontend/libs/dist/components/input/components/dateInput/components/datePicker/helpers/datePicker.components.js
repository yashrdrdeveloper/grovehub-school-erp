import { jsx as _jsx } from "react/jsx-runtime";
import { CalendarDays } from "lucide-react";
import { Button } from "../../../../../../button";
import { BUTTON_VARIANT } from "../../../../../../button/constants/button.variant";
import { Container } from "../../../../../../container";
import { Icon } from "../../../../../../icon";
import { ICON_SIZE } from "../../../../../../icon/constants/icon.size";
import { InputBase } from "../../../../inputBase";
import { CONTROL_SIZE } from "../../../../../../constants/controlSize";
import { INPUT_NATIVE_TEXT_TYPE } from "../../../../../constants/input.nativeType";
import { DatePickerPanel } from "../../datePickerPanel";
export const getDatePickerContent = (input) => {
    const { className, panelProps } = input;
    return (_jsx(Container, { className: className, children: _jsx(DatePickerPanel, { ...panelProps }) }));
};
export const getDatePickerCalendarAction = (input) => {
    const { label, onClick } = input;
    return (_jsx(Button, { "aria-label": label, onClick: onClick, size: CONTROL_SIZE.SM, type: "button", variant: BUTTON_VARIANT.GHOST, children: _jsx(Icon, { "aria-hidden": "true", icon: CalendarDays, size: ICON_SIZE.SMALL }) }));
};
export const getDatePickerInputTrigger = (input) => {
    const { className, disabled, inputProps, inputRef, label, readOnly, value } = input;
    return (_jsx(InputBase, { ...inputProps, "aria-haspopup": "dialog", "aria-label": label, "aria-invalid": inputProps["aria-invalid"], className: className, disabled: disabled, readOnly: readOnly, ref: inputRef, type: INPUT_NATIVE_TEXT_TYPE, value: value }));
};
