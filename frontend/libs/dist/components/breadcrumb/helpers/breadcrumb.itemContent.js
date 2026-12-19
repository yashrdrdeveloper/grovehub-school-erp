import { jsx as _jsx } from "react/jsx-runtime";
import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import { Link } from "../../link/Link";
import { TEXT_AS, TEXT_TONE, Text } from "../../text";
import { BREADCRUMB_CURRENT_PAGE } from "../constants/breadcrumb.labels";
export const getBreadcrumbItemContent = (item) => {
    const { current, href, label } = item;
    const isCurrentPage = _isEqual(current, true);
    if (isCurrentPage) {
        return _jsx(Text, { "aria-current": BREADCRUMB_CURRENT_PAGE, as: TEXT_AS.SPAN, tone: TEXT_TONE.PRIMARY, children: label });
    }
    if (_isUndefined(href)) {
        return _jsx(Text, { as: TEXT_AS.SPAN, tone: TEXT_TONE.MUTE, children: label });
    }
    return _jsx(Link, { href: href, children: label });
};
