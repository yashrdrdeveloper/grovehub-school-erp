export const getIconAccessibilityProps = (label) => {
    if (label === undefined) {
        return { "aria-hidden": true };
    }
    return { "aria-label": label, role: "img" };
};
