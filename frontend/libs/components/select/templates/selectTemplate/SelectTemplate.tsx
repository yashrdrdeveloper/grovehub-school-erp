import type React from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { Dropdown } from "../../../dropdown";
import { SelectPanel } from "../../components/selectPanel";
import { SelectTrigger } from "../../components/selectTrigger";
import { SELECT_TEMPLATE_DEVICE_CONFIG } from "./helpers/deviceConfig/selectTemplate.deviceConfig";
import type { SelectTemplateProps } from "./types/selectTemplate.props";

export const SelectTemplate = <TData, TValue>(
  props: SelectTemplateProps<TData, TValue>,
): React.JSX.Element => {
  const {
    disabled = false,
    label,
    onOpenChange,
    open,
    panelProps,
    triggerProps,
  } = props;
  const breakpoint = useBreakpoint();
  const deviceConfig = SELECT_TEMPLATE_DEVICE_CONFIG[breakpoint];

  return (
    <Dropdown
      content={
        <SelectPanel {...panelProps} className={deviceConfig.panelClassName} />
      }
      contentClassName={deviceConfig.popupClassName}
      label={label}
      onOpenChange={onOpenChange}
      open={open}
      trigger={<SelectTrigger {...triggerProps} disabled={disabled} />}
    />
  );
};
