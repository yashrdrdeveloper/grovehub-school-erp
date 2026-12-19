import { DateInput } from "../../../../../components/dateInput";
import { DateRangeInput } from "../../../../../components/dateInput/components/dateRangeInput";
import { DateTimeInput } from "../../../../../components/dateInput/DateTimeInput";
import { INPUT_TYPE } from "../../../../../constants/input.type";
import type { DateInputType } from "../../../../../constants/types/input.type";
import type { InputTemplateTypeConfig } from "../types/inputTemplate.typeConfig";

export const getDateInputTypeConfig = (): Record<DateInputType, InputTemplateTypeConfig> => {
  return {
    [INPUT_TYPE.DATE]: { renderer: DateInput },
    [INPUT_TYPE.DATE_RANGE]: { renderer: DateRangeInput },
    [INPUT_TYPE.DATE_TIME]: { renderer: DateTimeInput },
  };
};
