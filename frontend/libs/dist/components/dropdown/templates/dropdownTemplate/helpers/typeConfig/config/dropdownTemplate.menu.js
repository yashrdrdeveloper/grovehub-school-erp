import { MenuLayout } from "../../../layout/menuLayout";
export const getDropdownTemplateMenuConfig = (props) => {
    return { renderer: MenuLayout, rendererProps: props };
};
