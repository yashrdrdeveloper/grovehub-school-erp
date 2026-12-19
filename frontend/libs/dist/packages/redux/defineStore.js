export const defineStore = (definition) => {
    if (definition.id.trim() === "")
        throw new TypeError("Store id is required");
    return definition;
};
