import { createElement } from "react";
import { useBreakpoint } from "../../../../hooks/useBreakpoint";
import { CARD_DENSITY } from "../../constants/card.density";
import { CARD_TYPE } from "../../constants/card.type";
import { getCardTemplateDeviceConfig } from "./helpers/deviceConfig/cardTemplate.deviceConfig";
import { getCardTemplateRenderer } from "./helpers/cardTemplate.layout";
export const CardTemplate = (props) => {
    const { density = CARD_DENSITY.COMFORTABLE, type, ...rendererProps } = props;
    const breakpoint = useBreakpoint();
    const deviceConfig = getCardTemplateDeviceConfig(breakpoint);
    const cardType = type ?? CARD_TYPE.CUSTOM;
    const renderer = getCardTemplateRenderer(cardType);
    const resolvedRendererProps = {
        ...rendererProps,
        deviceClassName: deviceConfig.densityClassNames[density],
        type: cardType,
    };
    return createElement(renderer, resolvedRendererProps);
};
