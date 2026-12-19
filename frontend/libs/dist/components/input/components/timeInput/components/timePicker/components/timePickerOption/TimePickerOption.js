import { jsx as _jsx } from "react/jsx-runtime";
import { useEffect, useRef } from "react";
import { Button } from "../../../../../../../button";
import { BUTTON_VARIANT } from "../../../../../../../button/constants/button.variant";
import { CONTROL_SIZE } from "../../../../../../../constants/controlSize";
import { TIME_PICKER_OPTION_CLASSES } from "./styles/timePickerOption.classes";
export const TimePickerOption = (props) => {
    const { disabled = false, label, onSelect, selected, value } = props;
    const optionRef = useRef(null);
    const handleClick = () => onSelect(value);
    useEffect(() => {
        if (selected)
            optionRef.current?.scrollIntoView({ block: "center" });
    }, [selected]);
    return (_jsx(Button, { "aria-selected": selected, className: TIME_PICKER_OPTION_CLASSES, disabled: disabled, onClick: handleClick, ref: optionRef, role: "option", size: CONTROL_SIZE.SM, type: "button", variant: selected ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST, children: label }));
};
