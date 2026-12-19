import { jsx as _jsx } from "react/jsx-runtime";
import { forwardRef } from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { INPUT_TYPE } from "../../constants/input.type";
import { INPUT_TEMPLATE_DEVICE_CONFIG } from "./helpers/deviceConfig/inputTemplate.deviceConfig";
import { getInputTemplateTypeConfig } from "./helpers/typeConfig/inputTemplate.typeConfig";
import { getInputTemplateRendererProps } from "./helpers/inputTemplate.rendererProps";
export const InputTemplate = forwardRef((props, ref) => {
    const { type = INPUT_TYPE.TEXT } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = INPUT_TEMPLATE_DEVICE_CONFIG[breakpoint];
    const { renderer: Renderer } = getInputTemplateTypeConfig(type);
    const rendererProps = getInputTemplateRendererProps({
        deviceConfig,
        inputProps: props,
        inputRef: ref,
    });
    return _jsx(Renderer, { ...rendererProps });
});
InputTemplate.displayName = "InputTemplate";
