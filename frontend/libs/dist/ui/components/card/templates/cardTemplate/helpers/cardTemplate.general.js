import _isUndefined from "lodash/isUndefined";
import { CARD_TYPE } from "../../../constants/card.type";
export const isCustomCard = (props) => {
    const isDefaultType = _isUndefined(props.type);
    const isCustomType = props.type === CARD_TYPE.CUSTOM;
    return isDefaultType || isCustomType;
};
