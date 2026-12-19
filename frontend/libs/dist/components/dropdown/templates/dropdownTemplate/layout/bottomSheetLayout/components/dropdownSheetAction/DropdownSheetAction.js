import { jsx as _jsx } from "react/jsx-runtime";
import { Button } from "../../../../../../../button/Button";
import { getDropdownActionConfig } from "../../../../../../helpers/dropdown.action";
import { DROPDOWN_ACTION_BUTTON_CLASSES } from "../../../../../../styles/dropdown.itemClasses";
export const DropdownSheetAction = (props) => {
    const { action, onClose } = props;
    const actionConfig = getDropdownActionConfig(action);
    const handleSelect = () => {
        action.onSelect();
        onClose();
    };
    return (_jsx(Button, { className: DROPDOWN_ACTION_BUTTON_CLASSES, disabled: action.disabled, fullWidth: true, onClick: handleSelect, variant: actionConfig.buttonVariant, children: action.label }));
};
