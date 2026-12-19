export const getInputTemplateRendererProps = (input) => {
    return {
        deviceConfig: input.deviceConfig,
        inputProps: input.inputProps,
        inputRef: input.inputRef,
    };
};
