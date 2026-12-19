import { jsx as _jsx, Fragment as _Fragment, jsxs as _jsxs } from "react/jsx-runtime";
import { SelectFormValue } from "../selectFormValue";
import { SelectTemplate } from "../../templates/selectTemplate";
import { getSelectModeTemplateProps, useSelectOpenState, } from "../selectModeRenderer";
import { useSingleSelectValues } from "./hooks/useSingleSelectValues";
import { getSingleSelectLabel } from "./helpers/singleSelect.label";
import { getSingleSelectValues } from "./helpers/singleSelect.values";
export const SingleSelect = (props) => {
    const { name, onOpenChange, onValueChange, options, selectedOptions = [], value, } = props;
    const { open, onOpenChange: setOpen } = useSelectOpenState(onOpenChange);
    const { displayOptions, onSelect } = useSingleSelectValues({
        onValueChange,
        options,
        selectedOptions,
    });
    const handleSelect = (option) => {
        onSelect(option);
        setOpen(false);
    };
    const selectedValues = getSingleSelectValues(value);
    const displayValue = getSingleSelectLabel(displayOptions, value);
    const templateProps = getSelectModeTemplateProps(props, {
        displayValue,
        onOpenChange: setOpen,
        onSelect: handleSelect,
        open,
        selectedValues,
    });
    return (_jsxs(_Fragment, { children: [_jsx(SelectTemplate, { ...templateProps }), _jsx(SelectFormValue, { name: name, values: selectedValues })] }));
};
