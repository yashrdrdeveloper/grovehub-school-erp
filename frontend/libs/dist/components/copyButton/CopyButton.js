import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { useState } from "react";
import _size from "lodash/size";
import { Copy } from "lucide-react";
import { Button } from "../button";
import { BUTTON_VARIANT } from "../button/constants/button.variant";
import { CONTROL_SIZE } from "../constants/controlSize";
import { COPY_BUTTON_DEFAULT_LABEL } from "./constants/copyButton.text";
import { COPY_BUTTON_CLASSES, COPY_BUTTON_STATUS_CLASSES } from "./styles/copyButton.classes";
export const CopyButton = (props) => {
    const { disabled = false, label = COPY_BUTTON_DEFAULT_LABEL, value } = props;
    const [copied, setCopied] = useState(false);
    const handleCopy = async () => {
        if (_size(value) === 0)
            return;
        try {
            await navigator.clipboard.writeText(value);
            setCopied(true);
        }
        catch {
            setCopied(false);
        }
    };
    return (_jsxs(Button, { "aria-label": label, className: COPY_BUTTON_CLASSES, disabled: disabled, iconOnly: true, onClick: handleCopy, size: CONTROL_SIZE.SM, type: "button", variant: BUTTON_VARIANT.GHOST, children: [_jsx(Copy, { "aria-hidden": "true" }), copied && _jsx("span", { "aria-live": "polite", className: COPY_BUTTON_STATUS_CLASSES, children: __("Value copied") })] }));
};
