import { createElement } from "react";
import { getCardTemplateRenderer } from "./helpers/cardTemplate.layout";
export const CardTemplate = (props) => {
    const renderer = getCardTemplateRenderer(props);
    return createElement(renderer, props);
};
