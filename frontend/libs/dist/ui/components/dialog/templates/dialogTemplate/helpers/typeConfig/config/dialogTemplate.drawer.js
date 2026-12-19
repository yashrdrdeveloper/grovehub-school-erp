export const getDialogTemplateDrawerConfig = (deviceConfig, side) => {
    return { className: deviceConfig.drawerClassNames[side] };
};
