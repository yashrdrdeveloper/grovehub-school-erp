import { DateInput } from "../../../../../components/dateInput";
import { DateRangeInput } from "../../../../../components/dateInput/components/dateRangeInput";
import { DateTimeInput } from "../../../../../components/dateInput/DateTimeInput";
import { INPUT_TYPE } from "../../../../../constants/input.type";
export const getDateInputTypeConfig = () => {
    return {
        [INPUT_TYPE.DATE]: { renderer: DateInput },
        [INPUT_TYPE.DATE_RANGE]: { renderer: DateRangeInput },
        [INPUT_TYPE.DATE_TIME]: { renderer: DateTimeInput },
    };
};
