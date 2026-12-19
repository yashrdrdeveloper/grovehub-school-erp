import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import map from "lodash/map";
import { useMediaQuery } from "../../../hooks/useMediaQuery/useMediaQuery";
import { useState } from "react";
import { DROPDOWN_ACTION_BUTTON_CLASSES } from "./styles/dropdown.itemClasses";
import { DROPDOWN_TOUCH_QUERY } from "./constants/dropdown.touchQuery";
import { Button } from "../button/Button";
import { Sheet } from "../sheet/Sheet";
import { Stack } from "../stack/Stack";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "./components/dropdownMenu/DropdownMenu";
import { getDropdownActionClassName } from "./helpers/getDropdownActionClassName";
import { getDropdownActionVariant } from "./helpers/getDropdownActionVariant";
const DropdownActionButton = (props) => {
    const { action, onClose } = props;
    const handleSelect = () => {
        action.onSelect();
        onClose();
    };
    const variant = getDropdownActionVariant(action);
    return _jsx(Button, { className: DROPDOWN_ACTION_BUTTON_CLASSES, disabled: action.disabled, fullWidth: true, onClick: handleSelect, variant: variant, children: action.label });
};
export const Dropdown = (props) => {
    const { actions, label, trigger } = props;
    const isTouchSurface = useMediaQuery(DROPDOWN_TOUCH_QUERY);
    const [open, setOpen] = useState(false);
    const renderAction = (action) => _jsx(DropdownActionButton, { action: action, onClose: () => setOpen(false) }, action.id);
    const renderMenuItem = (action) => _jsx(DropdownMenuItem, { className: getDropdownActionClassName(action), disabled: action.disabled, onSelect: action.onSelect, children: action.label }, action.id);
    if (isTouchSurface)
        return _jsx(Sheet, { description: label, onOpenChange: setOpen, open: open, title: label, trigger: trigger, children: _jsx(Stack, { gap: "xs", children: map(actions, renderAction) }) });
    return _jsxs(DropdownMenu, { children: [_jsx(DropdownMenuTrigger, { asChild: true, children: trigger }), _jsx(DropdownMenuContent, { align: "end", "aria-label": label, children: map(actions, renderMenuItem) })] });
};
