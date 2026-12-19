import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../helpers/cn";
import { AlertAction } from "../alertAction/AlertAction";
import { ALERT_DATA_SLOT } from "../../constants/alert.dataSlots";
import { ALERT_STYLES } from "../../styles/alert.styles";
export const AlertSurface = (props) => {
    const { action, children, className, role, variant } = props;
    return (_jsxs("div", { className: cn(ALERT_STYLES({ variant }), className), "data-slot": ALERT_DATA_SLOT, role: role, children: [children, _jsx(AlertAction, { children: action })] }));
};
