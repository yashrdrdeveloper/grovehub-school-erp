import type { GetFormattedCurrency } from "../../utils/localization/types/getFormattedCurrency";
import type { GetFormattedDate } from "../../utils/localization/types/getFormattedDate";
import type { GetFormattedDateAndTime } from "../../utils/localization/types/getFormattedDateAndTime";
import type { GetFormattedNumber } from "../../utils/localization/types/getFormattedNumber";
import type { GetFormattedRelativeTime } from "../../utils/localization/types/getFormattedRelativeTime";
import type { GetFormattedTime } from "../../utils/localization/types/getFormattedTime";
import type { Translate } from "../../i18n/types/translate";
export interface LocalizationFacade {
    locale: string;
    __: Translate;
    getFormattedNumber: GetFormattedNumber;
    getFormattedCurrency: GetFormattedCurrency;
    getFormattedDate: GetFormattedDate;
    getFormattedTime: GetFormattedTime;
    getFormattedDateAndTime: GetFormattedDateAndTime;
    getFormattedRelativeTime: GetFormattedRelativeTime;
}
export type UseLocalization = () => LocalizationFacade;
