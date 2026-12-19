import type React from "react";
import { useState } from "react";

import { filterSelectOptions } from "../../helpers/select.options";
import { SelectModeRenderer } from "../selectModeRenderer";
import { getDefaultSelectOptions } from "./helpers/defaultSelectWrapper.options";
import { getDefaultSelectWrapperCommonProps } from "./helpers/defaultSelectWrapper.commonProps";
import type { DefaultSelectWrapperProps } from "./types/defaultSelectWrapper.props";

export const DefaultSelectWrapper = <TData, TValue>(
  props: DefaultSelectWrapperProps<TData, TValue>,
): React.JSX.Element => {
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

  return <SelectModeRenderer {...props} {...commonProps} />;
};
