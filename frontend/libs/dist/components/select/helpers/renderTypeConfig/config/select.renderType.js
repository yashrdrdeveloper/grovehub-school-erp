import React from "react";
import { AsyncSelectWrapper } from "../../../components/asyncSelectWrapper";
import { DefaultSelectWrapper } from "../../../components/defaultSelectWrapper";
import { SELECT_RENDER_TYPE } from "../../../constants/select.renderType";
const renderSelect = (props) => {
    const { renderType } = props;
    if (renderType === SELECT_RENDER_TYPE.ASYNC) {
        return React.createElement((AsyncSelectWrapper), props);
    }
    return React.createElement((DefaultSelectWrapper), props);
};
export const SELECT_RENDER_TYPE_CONFIG = {
    [SELECT_RENDER_TYPE.DEFAULT]: { renderer: renderSelect },
    [SELECT_RENDER_TYPE.ASYNC]: { renderer: renderSelect },
};
