import { jsxs as _jsxs } from "react/jsx-runtime";
import { Container, CONTAINER_TYPE } from "../../../container";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_OPTION_GROUP_CLASSES } from "./styles/selectOptionGroup.classes";
import { getSelectOptionGroupHeading, getSelectOptionGroupItems, } from "./helpers/selectOptionGroup.components";
export const SelectOptionGroup = (props) => {
    const { group } = props;
    const { label } = group;
    const heading = getSelectOptionGroupHeading(label);
    const items = getSelectOptionGroupItems(props);
    return (_jsxs(Container, { "aria-label": label, className: SELECT_OPTION_GROUP_CLASSES, gap: "xs", role: SELECT_ACCESSIBILITY_ROLE.GROUP, type: CONTAINER_TYPE.STACK, children: [heading, items] }));
};
