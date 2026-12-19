import { SecretInput } from "../../../../../components/secretInput";
import { TextInput } from "../../../../../components/textInput";
import { TimeInput } from "../../../../../components/timeInput";
import { NumberInput } from "../../../../../components/numberInput";
import { CurrencyInput } from "../../../../../components/currencyInput";
import { INPUT_TYPE } from "../../../../../constants/input.type";
import type { InputType, StandardInputType } from "../../../../../constants/types/input.type";
import type { InputTemplateTypeConfig } from "../types/inputTemplate.typeConfig";
import { getDateInputTypeConfig } from "./inputTemplate.dateType";
import { getPhoneNumberInputTypeConfig } from "./inputTemplate.phoneNumberType";

const getStandardInputTypeConfig = (): Record<StandardInputType, InputTemplateTypeConfig> => {
  return {
    [INPUT_TYPE.TEXT]: { renderer: TextInput },
    [INPUT_TYPE.EMAIL]: { renderer: TextInput },
    [INPUT_TYPE.SEARCH]: { renderer: TextInput },
    [INPUT_TYPE.URL]: { renderer: TextInput },
  };
};

export const INPUT_TEMPLATE_TYPE_CONFIG: Record<InputType, InputTemplateTypeConfig> = {
  ...getStandardInputTypeConfig(),
  [INPUT_TYPE.NUMBER]: { renderer: NumberInput },
  [INPUT_TYPE.CURRENCY]: { renderer: CurrencyInput },
  [INPUT_TYPE.SECRET]: { renderer: SecretInput },
  ...getPhoneNumberInputTypeConfig(),
  ...getDateInputTypeConfig(),
  [INPUT_TYPE.TIME]: { renderer: TimeInput },
};
