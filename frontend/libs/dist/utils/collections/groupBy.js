export const groupBy = (items, reader) => {
    const groups = new Map();
    for (const item of items) {
        const key = reader(item);
        const group = groups.get(key);
        if (group)
            group.push(item);
        else
            groups.set(key, [item]);
    }
    return groups;
};
