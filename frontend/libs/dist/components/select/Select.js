import { jsx as _jsx } from "react/jsx-runtime";
import { SELECT_RENDER_TYPE } from "./constants/select.renderType";
import { getSelectRenderTypeConfig } from "./helpers/renderTypeConfig";
export const Select = (props) => {
    const { renderType: requestedRenderType = SELECT_RENDER_TYPE.DEFAULT } = props;
    const renderTypeConfig = getSelectRenderTypeConfig(requestedRenderType);
    const Renderer = renderTypeConfig.renderer;
    return _jsx(Renderer, { ...props });
};
