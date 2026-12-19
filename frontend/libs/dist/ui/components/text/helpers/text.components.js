import { TEXT_AS_VS_RENDERER } from "../constants/text.asVsRenderer";
export const getTextComponent = (as) => {
    return TEXT_AS_VS_RENDERER[as];
};
