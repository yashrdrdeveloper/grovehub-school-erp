import { jsx as _jsx } from "react/jsx-runtime";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _isEqual from "lodash/isEqual";
import _some from "lodash/some";
import { SelectGroupHeading } from "../../selectGroupHeading";
import { SelectOptionItem } from "../../selectOptionItem";
export const getSelectOptionGroupItems = (props) => {
    const { group, itemRenderer, onSelect, selectedValues, type } = props;
    const { options } = group;
    const renderItem = _partial((renderSelectOptionGroupItem), itemRenderer, onSelect, selectedValues, type);
    return _map(options, renderItem);
};
export const getSelectOptionGroupHeading = (label) => {
    if (label === undefined) {
        return null;
    }
    return _jsx(SelectGroupHeading, { children: label });
};
const renderSelectOptionGroupItem = (itemRenderer, onSelect, selectedValues, type, option) => {
    const { value } = option;
    const matchesSelectedValue = _partial(isSelectedValue, value);
    const selected = _some(selectedValues, matchesSelectedValue);
    const handleSelect = _partial(onSelect, option);
    return (_jsx(SelectOptionItem, { itemRenderer: itemRenderer, onSelect: handleSelect, option: option, selected: selected, type: type }, String(value)));
};
const isSelectedValue = (selectedValue, currentValue) => {
    return _isEqual(selectedValue, currentValue);
};
