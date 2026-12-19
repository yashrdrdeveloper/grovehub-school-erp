import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../helpers/cn";
import { ALERT_DESCRIPTION_DATA_SLOT } from "./constants/alertDescription.dataSlot";
import { ALERT_DESCRIPTION_CLASSES } from "./styles/alertDescription.classes";
export const AlertDescription = (props) => {
    const { children, className, ...rest } = props;
    return _jsx("div", { className: cn(ALERT_DESCRIPTION_CLASSES, className), "data-slot": ALERT_DESCRIPTION_DATA_SLOT, ...rest, children: children });
};
