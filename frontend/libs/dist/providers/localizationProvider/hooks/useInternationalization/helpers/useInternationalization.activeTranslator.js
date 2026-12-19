let activeTranslator = null;
export const setActiveTranslator = (translate) => {
    activeTranslator = translate;
};
export const getActiveTranslator = () => {
    if (activeTranslator === null)
        throw new Error("__ must be used within LibraryProvider.");
    return activeTranslator;
};
