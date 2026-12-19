import { jsx as _jsx } from "react/jsx-runtime";
import { CardTemplate } from "./templates/cardTemplate/CardTemplate";
export const Card = (props) => {
    return _jsx(CardTemplate, { ...props });
};
