import { X } from "lucide-react";
import filter from "lodash/filter";
import { forwardRef, useContext } from "react";
import { Input as InputPrimitive } from "./components/inputBase/InputBase";
import { cn } from "../../helpers/cn";
import { FormFieldContext } from "../formField/helpers/formFieldContext";
import type { InputProps } from "./types/input.props";
import { __ } from "../../../i18n/translate";
import { INPUT_ADORNED_SURFACE_CLASSES, INPUT_ADORNED_WRAPPER_CLASSES, INPUT_ADORNMENT_CLASSES, INPUT_CLEAR_ACTION_CLASSES, INPUT_CLEAR_ICON_CLASSES, INPUT_DISABLED_CLASSES, INPUT_INVALID_CLASSES, INPUT_PREFIX_PADDING_CLASSES, INPUT_SUFFIX_PADDING_CLASSES, INPUT_SURFACE_CLASSES } from "./styles/input.classes";

export const Input = forwardRef<HTMLInputElement, InputProps>((props, ref) => {
  const { clearable = false, className, invalid = false, onClear, prefix, size = "md", suffix, ...rest } = props;
  const field = useContext(FormFieldContext);
  let fieldErrorId: string | undefined;
  if (field?.hasError) fieldErrorId = field.errorId;
  const describedBy = filter([rest["aria-describedby"], field?.descriptionId, fieldErrorId], (value) => value !== undefined && value !== "").join(" ") || undefined;
  const effectiveInvalid = invalid || Boolean(field?.hasError);
  const input = (
    <InputPrimitive
      aria-describedby={describedBy}
      aria-invalid={effectiveInvalid || undefined}
      className={cn(INPUT_SURFACE_CLASSES, prefix && INPUT_PREFIX_PADDING_CLASSES, (suffix || clearable) && INPUT_SUFFIX_PADDING_CLASSES, (prefix || suffix || clearable) && INPUT_ADORNED_SURFACE_CLASSES, className)}
      data-size={size}
      id={rest.id ?? field?.id}
      ref={ref}
      required={rest.required ?? field?.required}
      {...rest}
    />
  );

  if (!prefix && !suffix && !clearable) return input;
  let prefixNode: React.ReactNode;
  let suffixNode: React.ReactNode;
  let clearAction: React.ReactNode;
  if (prefix) prefixNode = <span className={INPUT_ADORNMENT_CLASSES}>{prefix}</span>;
  if (suffix) suffixNode = <span className={INPUT_ADORNMENT_CLASSES}>{suffix}</span>;
  if (clearable && onClear !== undefined) clearAction = <InputClearAction onClear={onClear} />;
  return (
    <div className={cn(INPUT_ADORNED_WRAPPER_CLASSES, effectiveInvalid && INPUT_INVALID_CLASSES, props.disabled && INPUT_DISABLED_CLASSES)}>
      {prefixNode}
      {input}
      {clearAction}
      {suffixNode}
    </div>
  );
});

Input.displayName = "Input";

const InputClearAction: React.FC<{ onClear: () => void }> = (props) => {
  const { onClear } = props;
  return <button aria-label={__("Clear field")} className={INPUT_CLEAR_ACTION_CLASSES} onClick={onClear} type="button"><X aria-hidden="true" className={INPUT_CLEAR_ICON_CLASSES} /></button>;
};
