import type { SelectPanelProps } from "../../../components/selectPanel/types/selectPanel.props";
import type { SelectTriggerProps } from "../../../components/selectTrigger/types/selectTrigger.props";
export interface SelectTemplateProps<TData, TValue> {
    label: string;
    triggerProps: SelectTriggerProps;
    panelProps: SelectPanelProps<TData, TValue>;
    open: boolean;
    disabled?: boolean;
    onOpenChange: (open: boolean) => void;
}
