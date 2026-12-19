import { jsx as _jsx, Fragment as _Fragment, jsxs as _jsxs } from "react/jsx-runtime";
import { SelectFormValue } from "../selectFormValue";
import { SelectTemplate } from "../../templates/selectTemplate";
import { getSelectModeTemplateProps, useSelectOpenState, } from "../selectModeRenderer";
import { useMultiSelectValues } from "./hooks/useMultiSelectValues";
import { getMultiSelectLabels } from "./helpers/multiSelect.labels";
export const MultiSelect = (props) => {
    const { name, onOpenChange, onValueChange, options, selectedOptions = [], value = [], } = props;
    const { open, onOpenChange: setOpen } = useSelectOpenState(onOpenChange);
    const { displayOptions, onSelect } = useMultiSelectValues({
        onValueChange,
        options,
        selectedOptions,
        value,
    });
    const displayValue = getMultiSelectLabels(displayOptions, value);
    const templateProps = getSelectModeTemplateProps(props, {
        displayValue,
        onOpenChange: setOpen,
        onSelect,
        open,
        selectedValues: value,
    });
    return (_jsxs(_Fragment, { children: [_jsx(SelectTemplate, { ...templateProps }), _jsx(SelectFormValue, { name: name, values: value })] }));
};
