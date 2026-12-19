import uniqBy from "lodash/uniqBy";
export const uniqueBy = (items, reader) => {
    return uniqBy(items, reader);
};
