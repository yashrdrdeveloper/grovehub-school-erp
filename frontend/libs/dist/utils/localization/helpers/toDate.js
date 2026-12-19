export const toDate = (value) => {
    if (typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/u.test(value))
        return new Date(`${value}T00:00:00.000Z`);
    return value instanceof Date ? new Date(value.getTime()) : new Date(value);
};
