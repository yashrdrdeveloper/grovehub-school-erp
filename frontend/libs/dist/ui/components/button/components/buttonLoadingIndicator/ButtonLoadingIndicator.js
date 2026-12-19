import { jsx as _jsx } from "react/jsx-runtime";
import { LoaderCircle } from "lucide-react";
import { BUTTON_LOADING_ICON_CLASSES } from "./styles/buttonLoadingIndicator.classes";
export const ButtonLoadingIndicator = (props) => {
    const { loading } = props;
    if (!loading)
        return null;
    return _jsx(LoaderCircle, { "aria-hidden": "true", className: BUTTON_LOADING_ICON_CLASSES });
};
