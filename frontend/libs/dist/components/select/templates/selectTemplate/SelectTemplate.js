import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { Dropdown } from "../../../dropdown";
import { SelectPanel } from "../../components/selectPanel";
import { SelectTrigger } from "../../components/selectTrigger";
import { SELECT_TEMPLATE_DEVICE_CONFIG } from "./helpers/deviceConfig/selectTemplate.deviceConfig";
export const SelectTemplate = (props) => {
    const { disabled = false, label, onOpenChange, open, panelProps, triggerProps, } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = SELECT_TEMPLATE_DEVICE_CONFIG[breakpoint];
    return (_jsx(Dropdown, { content: _jsx(SelectPanel, { ...panelProps, className: deviceConfig.panelClassName }), contentClassName: deviceConfig.popupClassName, label: label, onOpenChange: onOpenChange, open: open, trigger: _jsx(SelectTrigger, { ...triggerProps, disabled: disabled }) }));
};
