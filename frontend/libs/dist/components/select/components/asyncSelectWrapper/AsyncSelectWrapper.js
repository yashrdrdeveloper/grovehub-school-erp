import { jsx as _jsx } from "react/jsx-runtime";
import { useState } from "react";
import { SELECT_DEFAULT_PAGE_SIZE } from "../../constants/select.defaults";
import { mapSelectDataToOptions } from "../../helpers/select.options";
import { SelectModeRenderer } from "../selectModeRenderer";
import { getAsyncSelectWrapperModeProps } from "./helpers/asyncSelectWrapper.modeProps";
import { useAsyncOptions } from "./hooks/useAsyncOptions";
export const AsyncSelectWrapper = (props) => {
    const { fieldOptionMapper, loadOptions, pageSize = SELECT_DEFAULT_PAGE_SIZE, } = props;
    const [open, setOpen] = useState(false);
    const [searchText, setSearchText] = useState("");
    const asyncOptions = useAsyncOptions({
        enabled: open,
        loadOptions,
        pageSize,
        searchText,
    });
    const handleOpenChange = (nextOpen) => {
        setOpen(nextOpen);
        if (!nextOpen)
            setSearchText("");
    };
    const { items } = asyncOptions;
    const options = mapSelectDataToOptions(items, fieldOptionMapper);
    const modeProps = getAsyncSelectWrapperModeProps(props, {
        asyncOptions,
        onOpenChange: handleOpenChange,
        onSearchChange: setSearchText,
        options,
        searchText,
    });
    return _jsx(SelectModeRenderer, { ...modeProps });
};
