import { jsx as _jsx } from "react/jsx-runtime";
import { CONTROL_SIZE } from "../constants/controlSize";
import { BUTTON_VARIANT } from "./constants/button.variant";
import { ButtonTemplate } from "./templates/buttonTemplate/ButtonTemplate";
export const Button = (props) => {
    const { children, fullWidth = false, loading = false, size = CONTROL_SIZE.MD, variant = BUTTON_VARIANT.PRIMARY, ...rest } = props;
    return (_jsx(ButtonTemplate, { fullWidth: fullWidth, loading: loading, size: size, variant: variant, ...rest, children: children }));
};
