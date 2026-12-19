import _isUndefined from "lodash/isUndefined";
import { CARD_TYPE } from "../../../constants/card.type";
import { CustomCardTemplate } from "../layout/customCardTemplate/CustomCardTemplate";
import { StructuredCardTemplate } from "../layout/structuredCardTemplate/StructuredCardTemplate";
export const CARD_TYPE_VS_RENDERER = {
    [CARD_TYPE.CUSTOM]: CustomCardTemplate,
    [CARD_TYPE.STRUCTURED]: StructuredCardTemplate,
};
export const getCardTemplateRenderer = (props) => {
    if (_isUndefined(props.type)) {
        return CARD_TYPE_VS_RENDERER[CARD_TYPE.CUSTOM];
    }
    return CARD_TYPE_VS_RENDERER[props.type];
};
