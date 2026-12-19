export const isAbortError = (value) => {
    return typeof value === "object" && value !== null && "name" in value && value.name === "AbortError";
};
