import { jsx as _jsx } from "react/jsx-runtime";
import { AlertContent } from "./components/alertContent/AlertContent";
import { ALERT_VARIANT } from "./constants/alert.variant";
import { AlertTemplate } from "./templates/alertTemplate/AlertTemplate";
export const Alert = (props) => {
    const { action, description, title, variant = ALERT_VARIANT.DEFAULT, ...rest } = props;
    return (_jsx(AlertTemplate, { ...rest, action: action, variant: variant, children: _jsx(AlertContent, { description: description, title: title }) }));
};
