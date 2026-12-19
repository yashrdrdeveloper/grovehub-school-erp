import { jsx as _jsx } from "react/jsx-runtime";
import { SELECT_TYPE } from "../../constants/select.type";
import { MultiSelect } from "../multiSelect";
import { SingleSelect } from "../singleSelect";
export const SelectModeRenderer = (props) => {
    const { type } = props;
    if (type === SELECT_TYPE.MULTI_SELECT) {
        return _jsx(MultiSelect, { ...props });
    }
    return _jsx(SingleSelect, { ...props });
};
