import type { SelectModeRendererProps } from "../../types/selectModeRenderer.props";
import type { SelectOption } from "../../../../types/select.props";
import type { SelectTemplateProps } from "../../../../templates/selectTemplate/types/selectTemplate.props";
export interface SelectModeTemplatePropsOptions<TData, TValue> {
    displayValue: string;
    selectedValues: readonly TValue[];
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onSelect: (option: SelectOption<TValue, TData>) => void;
}
export type GetSelectModeTemplateProps = <TData, TValue>(props: SelectModeRendererProps<TData, TValue>, options: SelectModeTemplatePropsOptions<TData, TValue>) => SelectTemplateProps<TData, TValue>;
