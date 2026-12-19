import type { GetInputTemplateRendererProps } from "./types/inputTemplate.rendererProps";

export const getInputTemplateRendererProps: GetInputTemplateRendererProps = (
  input,
) => {
  return {
    deviceConfig: input.deviceConfig,
    inputProps: input.inputProps,
    inputRef: input.inputRef,
  };
};
