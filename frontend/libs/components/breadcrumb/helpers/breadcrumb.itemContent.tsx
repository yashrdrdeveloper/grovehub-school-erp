import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import { Link } from "../../link/Link";
import { TEXT_AS, TEXT_TONE, Text } from "../../text";
import { BREADCRUMB_CURRENT_PAGE } from "../constants/breadcrumb.labels";
import type { GetBreadcrumbItemContent } from "./types/breadcrumb.itemContent";

export const getBreadcrumbItemContent: GetBreadcrumbItemContent = (item) => {
  const { current, href, label } = item;
  const isCurrentPage = _isEqual(current, true);

  if (isCurrentPage) {
    return <Text aria-current={BREADCRUMB_CURRENT_PAGE} as={TEXT_AS.SPAN} tone={TEXT_TONE.PRIMARY}>{label}</Text>;
  }

  if (_isUndefined(href)) {
    return <Text as={TEXT_AS.SPAN} tone={TEXT_TONE.MUTE}>{label}</Text>;
  }

  return <Link href={href}>{label}</Link>;
};
