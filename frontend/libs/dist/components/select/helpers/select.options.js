import _filter from "lodash/filter";
import _includes from "lodash/includes";
import _isUndefined from "lodash/isUndefined";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _size from "lodash/size";
import _toLower from "lodash/toLower";
import _trim from "lodash/trim";
const mapSelectDataItem = (fieldOptionMapper, dataItem) => {
    const { value: mapValue, label: mapLabel, group: mapGroup, disabled: mapDisabled, } = fieldOptionMapper;
    const option = {
        value: mapValue(dataItem),
        label: mapLabel(dataItem),
        data: dataItem,
    };
    const groupProps = getSelectOptionGroupProps(mapGroup, dataItem);
    const disabledProps = getSelectOptionDisabledProps(mapDisabled, dataItem);
    return { ...option, ...groupProps, ...disabledProps };
};
export const mapSelectDataToOptions = (data, fieldOptionMapper) => {
    const mapDataItem = _partial(mapSelectDataItem, fieldOptionMapper);
    return _map(data, mapDataItem);
};
export const filterSelectOptions = (options, searchText) => {
    const normalizedSearchText = _toLower(_trim(searchText));
    if (_size(normalizedSearchText) === 0) {
        return [...options];
    }
    const matchesSearchText = _partial(selectOptionMatchesSearch, normalizedSearchText);
    return _filter(options, matchesSearchText);
};
const selectOptionMatchesSearch = (normalizedSearchText, option) => {
    const { label } = option;
    const normalizedLabel = _toLower(label);
    return _includes(normalizedLabel, normalizedSearchText);
};
const getSelectOptionGroupProps = (mapper, dataItem) => {
    if (_isUndefined(mapper)) {
        return {};
    }
    const group = mapper(dataItem);
    if (_isUndefined(group)) {
        return {};
    }
    return { group };
};
const getSelectOptionDisabledProps = (mapper, dataItem) => {
    if (_isUndefined(mapper)) {
        return {};
    }
    const disabled = mapper(dataItem);
    return { disabled };
};
