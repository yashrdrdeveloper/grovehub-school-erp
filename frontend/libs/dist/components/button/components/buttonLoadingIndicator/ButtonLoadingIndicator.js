import { jsx as _jsx } from "react/jsx-runtime";
import { LoaderCircle } from "lucide-react";
import { cn } from "../../../../utils/cn";
import { BUTTON_LOADING_ICON_CLASSES } from "./styles/buttonLoadingIndicator.classes";
export const ButtonLoadingIndicator = (props) => {
    const { className } = props;
    return (_jsx(LoaderCircle, { "aria-hidden": "true", className: cn(BUTTON_LOADING_ICON_CLASSES, className) }));
};
