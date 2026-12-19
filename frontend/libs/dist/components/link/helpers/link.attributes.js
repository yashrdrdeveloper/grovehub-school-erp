export const getResolvedLinkRel = (external, rel) => {
    if (rel !== undefined || !external)
        return rel;
    return "noreferrer";
};
export const getResolvedLinkTarget = (external, target) => {
    if (target !== undefined || !external)
        return target;
    return "_blank";
};
