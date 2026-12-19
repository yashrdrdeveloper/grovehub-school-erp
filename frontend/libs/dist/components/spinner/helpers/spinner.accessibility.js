export const getSpinnerAccessibilityProps = (label) => {
    if (label === undefined)
        return { "aria-hidden": true };
    return { "aria-label": label, role: "status" };
};
