import * as React from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { cn } from "../../../../utils/cn";
import { ButtonContent } from "../../components/buttonContent";
import { ButtonBase } from "../../components/buttonBase/ButtonBase";
import { BUTTON_BASE_SIZE } from "../../constants/button.baseSize";
import { BUTTON_PRIMITIVE_VARIANT } from "../../constants/button.variants";
import { getButtonTemplateDeviceConfig } from "./helpers/deviceConfig/buttonTemplate.deviceConfig";
import {
  BUTTON_TEMPLATE_FULL_WIDTH_CLASSES,
  BUTTON_TEMPLATE_ICON_ONLY_CLASSES,
} from "./styles/buttonTemplate.classes";
import type { ButtonTemplateProps } from "./types/buttonTemplate.props";

export const ButtonTemplate = (
  props: ButtonTemplateProps,
): React.JSX.Element => {
  const {
    children,
    className,
    disabled,
    fullWidth,
    iconOnly,
    loading,
    prefix,
    showIconOnMobileAndTablet,
    size,
    suffix,
    variant,
    ...rest
  } = props;
  const breakpoint = useBreakpoint();
  const deviceConfig = getButtonTemplateDeviceConfig(breakpoint);
  const buttonClassName = cn(
    deviceConfig.className,
    fullWidth && BUTTON_TEMPLATE_FULL_WIDTH_CLASSES,
    iconOnly && BUTTON_TEMPLATE_ICON_ONLY_CLASSES,
    className,
  );
  const isDisabled = disabled || loading;

  return (
    <ButtonBase
      {...rest}
      aria-busy={loading}
      className={buttonClassName}
      data-size={size}
      disabled={isDisabled}
      size={BUTTON_BASE_SIZE.DEFAULT}
      variant={BUTTON_PRIMITIVE_VARIANT[variant]}
    >
      <ButtonContent
        labelClassName={cn(
          showIconOnMobileAndTablet && deviceConfig.iconLabelClassName,
        )}
        loading={loading}
        prefix={prefix}
        suffix={suffix}
      >
        {children}
      </ButtonContent>
    </ButtonBase>
  );
};
