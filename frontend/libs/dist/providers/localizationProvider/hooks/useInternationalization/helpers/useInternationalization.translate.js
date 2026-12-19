import { getActiveTranslator } from "./useInternationalization.activeTranslator";
export const __ = (message, values) => {
    const translate = getActiveTranslator();
    if (values === undefined)
        return translate(message);
    return translate(message, values);
};
