import { forwardRef } from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { INPUT_TYPE } from "../../constants/input.type";
import { INPUT_TEMPLATE_DEVICE_CONFIG } from "./helpers/deviceConfig/inputTemplate.deviceConfig";
import { getInputTemplateTypeConfig } from "./helpers/typeConfig/inputTemplate.typeConfig";
import { getInputTemplateRendererProps } from "./helpers/inputTemplate.rendererProps";
import type { InputProps } from "../../types/input.props";

export const InputTemplate = forwardRef<HTMLInputElement, InputProps>(
  (props, ref) => {
    const { type = INPUT_TYPE.TEXT } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = INPUT_TEMPLATE_DEVICE_CONFIG[breakpoint];
    const { renderer: Renderer } = getInputTemplateTypeConfig(type);
    const rendererProps = getInputTemplateRendererProps({
      deviceConfig,
      inputProps: props,
      inputRef: ref,
    });

    return <Renderer {...rendererProps} />;
  },
);

InputTemplate.displayName = "InputTemplate";
