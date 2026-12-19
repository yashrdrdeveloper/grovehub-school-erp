import { jsx as _jsx } from "react/jsx-runtime";
import { ALERT_ACTION_DATA_SLOT } from "./constants/alertAction.dataSlot";
import { ALERT_ACTION_CLASSES } from "./styles/alertAction.classes";
export const AlertAction = (props) => {
    const { children } = props;
    if (children === undefined || children === null || children === false)
        return null;
    return _jsx("div", { className: ALERT_ACTION_CLASSES, "data-slot": ALERT_ACTION_DATA_SLOT, children: children });
};
