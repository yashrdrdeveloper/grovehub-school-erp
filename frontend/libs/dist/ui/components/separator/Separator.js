import { jsx as _jsx } from "react/jsx-runtime";
import { Separator as SeparatorBase } from "./components/separatorBase/SeparatorBase";
export const Separator = (props) => {
    const { decorative = true, orientation = "horizontal", className } = props;
    return _jsx(SeparatorBase, { className: className, decorative: decorative, orientation: orientation });
};
