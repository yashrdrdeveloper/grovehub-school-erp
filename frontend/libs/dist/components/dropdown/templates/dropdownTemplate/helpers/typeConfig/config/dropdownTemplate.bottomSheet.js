import { BottomSheetLayout } from "../../../layout/bottomSheetLayout";
export const getDropdownTemplateBottomSheetConfig = (props) => {
    return { renderer: BottomSheetLayout, rendererProps: props };
};
