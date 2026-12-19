import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../helpers/cn";
import { ALERT_TITLE_DATA_SLOT } from "./constants/alertTitle.dataSlot";
import { ALERT_TITLE_CLASSES } from "./styles/alertTitle.classes";
export const AlertTitle = (props) => {
    const { children, className, ...rest } = props;
    return _jsx("div", { className: cn(ALERT_TITLE_CLASSES, className), "data-slot": ALERT_TITLE_DATA_SLOT, ...rest, children: children });
};
