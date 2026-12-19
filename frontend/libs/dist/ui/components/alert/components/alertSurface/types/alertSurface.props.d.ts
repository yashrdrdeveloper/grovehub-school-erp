import type { AlertRole } from "../../../constants/types/alert.role";
import type { AlertTemplateProps } from "../../../templates/alertTemplate/types/alertTemplate.props";
export interface AlertSurfaceProps extends AlertTemplateProps {
    role: AlertRole;
}
