import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { LoaderCircle } from "lucide-react";
import { cn } from "../../utils/cn";
import { SPINNER_DEFAULT_SIZE } from "./constants/spinner.defaults";
import { getSpinnerAccessibilityProps } from "./helpers/spinner.accessibility";
import { getSpinnerLabel } from "./helpers/spinner.components";
import { SPINNER_ICON_CLASSES, SPINNER_SIZE_CLASSES, SPINNER_WRAPPER_CLASSES } from "./styles/spinner.classes";
export const Spinner = (props) => {
    const { className, label, size = SPINNER_DEFAULT_SIZE, ...rest } = props;
    const accessibilityProps = getSpinnerAccessibilityProps(label);
    const spinnerLabel = getSpinnerLabel(label);
    return (_jsxs("span", { className: cn(SPINNER_WRAPPER_CLASSES, className), ...accessibilityProps, ...rest, children: [_jsx(LoaderCircle, { "aria-hidden": "true", className: cn(SPINNER_ICON_CLASSES, SPINNER_SIZE_CLASSES[size]) }), spinnerLabel] }));
};
