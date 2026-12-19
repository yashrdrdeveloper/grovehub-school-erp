import { PhoneNumberInput } from "../../../../../components/phoneNumberInput";
import { INPUT_TYPE } from "../../../../../constants/input.type";
import type { PhoneNumberInputType } from "../../../../../constants/types/input.type";
import type { InputTemplateTypeConfig } from "../types/inputTemplate.typeConfig";

export const getPhoneNumberInputTypeConfig = (): Record<PhoneNumberInputType, InputTemplateTypeConfig> => {
  return {
    [INPUT_TYPE.PHONE_NUMBER]: { renderer: PhoneNumberInput },
  };
};
