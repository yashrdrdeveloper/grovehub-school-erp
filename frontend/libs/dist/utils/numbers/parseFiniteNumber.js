export const parseFiniteNumber = (value) => {
    if (typeof value === "string" && value.trim() === "")
        return undefined;
    const parsed = typeof value === "number" ? value : Number(value);
    return Number.isFinite(parsed) ? parsed : undefined;
};
