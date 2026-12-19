import { interpolate } from "./interpolate";
export const createTranslator = (catalog) => {
    return (message, values) => {
        return interpolate(catalog[message] ?? message, values);
    };
};
