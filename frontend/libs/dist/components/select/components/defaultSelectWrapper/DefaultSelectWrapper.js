import { jsx as _jsx } from "react/jsx-runtime";
import { useState } from "react";
import { filterSelectOptions } from "../../helpers/select.options";
import { SelectModeRenderer } from "../selectModeRenderer";
import { getDefaultSelectOptions } from "./helpers/defaultSelectWrapper.options";
import { getDefaultSelectWrapperCommonProps } from "./helpers/defaultSelectWrapper.commonProps";
export const DefaultSelectWrapper = (props) => {
    const { data, fieldOptionMapper, options: providedOptions } = props;
    const [searchText, setSearchText] = useState("");
    const sourceOptions = getDefaultSelectOptions({
        data,
        fieldOptionMapper,
        options: providedOptions,
    });
    const options = filterSelectOptions(sourceOptions, searchText);
    const commonProps = getDefaultSelectWrapperCommonProps(props, {
        onSearchChange: setSearchText,
        options,
        searchText,
    });
    return _jsx(SelectModeRenderer, { ...props, ...commonProps });
};
