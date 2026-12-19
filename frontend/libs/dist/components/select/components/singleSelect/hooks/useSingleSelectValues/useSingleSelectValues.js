import { useState } from "react";
import _unionBy from "lodash/unionBy";
export const useSingleSelectValues = (input) => {
    const { onValueChange, options, selectedOptions } = input;
    const [knownOptions, setKnownOptions] = useState([]);
    const displayOptions = _unionBy(options, selectedOptions, knownOptions, "value");
    const onSelect = (option) => {
        const { value } = option;
        setKnownOptions(_unionBy(knownOptions, [option], "value"));
        onValueChange(value, option);
    };
    return { displayOptions, onSelect };
};
