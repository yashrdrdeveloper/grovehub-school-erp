import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { ButtonBase } from "../../components/buttonBase/ButtonBase";
import { ButtonLoadingIndicator } from "../../components/buttonLoadingIndicator/ButtonLoadingIndicator";
import { BUTTON_BASE_SIZE } from "../../constants/button.baseSize";
import { BUTTON_PRIMITIVE_VARIANT } from "../../constants/button.variants";
import { getButtonTemplateConfig } from "./helpers/buttonTemplate.config";
import { BUTTON_TEMPLATE_FULL_WIDTH_CLASSES } from "./styles/buttonTemplate.classes";
export const ButtonTemplate = (props) => {
    const { children, className, disabled, fullWidth, loading, size, variant, ...rest } = props;
    const breakpoint = useBreakpoint();
    const config = getButtonTemplateConfig(breakpoint);
    const buttonClassName = cn(config.className, fullWidth && BUTTON_TEMPLATE_FULL_WIDTH_CLASSES, className);
    const isDisabled = disabled || loading;
    return (_jsxs(ButtonBase, { ...rest, "aria-busy": loading, className: buttonClassName, "data-size": size, disabled: isDisabled, size: BUTTON_BASE_SIZE.DEFAULT, variant: BUTTON_PRIMITIVE_VARIANT[variant], children: [_jsx(ButtonLoadingIndicator, { loading: loading }), children] }));
};
