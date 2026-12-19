import isFunction from "lodash/isFunction";
export const resolveControllableStateValue = (next, current) => {
    if (isFunction(next))
        return next(current);
    return next;
};
