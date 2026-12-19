import { jsx as _jsx } from "react/jsx-runtime";
import _defaultTo from "lodash/defaultTo";
import { ChevronDown } from "lucide-react";
import { Button } from "../../button";
import { BUTTON_VARIANT } from "../../button/constants/button.variant";
import { CONTROL_SIZE } from "../../constants/controlSize";
export const getCountryPickerTrigger = (props) => {
    const { className, currentLabel, disabled, label, trigger } = props;
    const defaultTrigger = (_jsx(Button, { "aria-label": __(label), className: className, disabled: disabled, size: CONTROL_SIZE.SM, suffix: _jsx(ChevronDown, { "aria-hidden": "true", className: "size-3" }), type: "button", variant: BUTTON_VARIANT.GHOST, children: currentLabel }));
    return _defaultTo(trigger, defaultTrigger);
};
