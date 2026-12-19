import type React from "react";
import { cn } from "../../../../utils/cn";
import { CopyButton } from "../../../copyButton";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { INPUT_CLEAR_LABEL } from "../../constants/input.text";
import { InputAdornment } from "../inputAdornment";
import { InputClearAction } from "../inputClearAction";
import { INPUT_TEMPLATE_ACTIONS_CLASSES, INPUT_TEMPLATE_WRAPPER_CLASSES } from "../../templates/inputTemplate/styles/inputTemplate.classes";
import type { InputBaseWrapperProps } from "./types/inputBaseWrapper.props";

export const InputBaseWrapper: React.FC<InputBaseWrapperProps> = (props) => {
  const { ariaInvalid, children, className, clearable = false, copyEnabled = false, copyValue = "", deviceConfig, disabled = false, invalid = false, onClear, prefix, size = CONTROL_SIZE.MD, suffix } = props;
  const effectiveInvalid = invalid || ariaInvalid === true || ariaInvalid === "true";
  const wrapperClassName = cn(INPUT_TEMPLATE_WRAPPER_CLASSES, deviceConfig.wrapperClassName, className);
  const clearLabel = __(INPUT_CLEAR_LABEL);

  return (
    <div aria-invalid={effectiveInvalid} className={wrapperClassName} data-disabled={disabled} data-size={size} data-slot="input-control">
      <InputAdornment>{prefix}</InputAdornment>
      {children}
      <div className={INPUT_TEMPLATE_ACTIONS_CLASSES}>
        <InputAdornment>{suffix}</InputAdornment>
        {copyEnabled && <CopyButton disabled={disabled} value={copyValue} />}
        <InputClearAction clearable={clearable} disabled={disabled} label={clearLabel} onClear={onClear} />
      </div>
    </div>
  );
};
