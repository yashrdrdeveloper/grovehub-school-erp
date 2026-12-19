import type React from "react";
import { Container, CONTAINER_TYPE } from "@groovehub/frontend-libs/components/container";
import { DEVICE, DEVICE_PRESETS } from "../../constants/device";
import type { FixedDevice } from "../../constants/types/device";
import styles from "./styles/DevicePreview.module.css";
import type { DevicePreviewProps } from "./types/devicePreview.props";

export const DevicePreview: React.FC<DevicePreviewProps> = (props) => {
  const { compact = false, device, entryId, theme, version } = props;
  const preset = DEVICE_PRESETS[device];
  const deviceClassName = getDeviceClassName(device, compact);
  const source = `/?devicePreview=${encodeURIComponent(entryId)}&device=${device}&theme=${theme}`;

  return (
    <Container className={`${styles.viewportScroll} ${deviceClassName}`} type={CONTAINER_TYPE.SECTION}>
      <iframe
        aria-label={`${preset.label} preview, ${preset.width} by ${preset.height} pixels`}
        className={styles.viewport}
        height={preset.height}
        key={`${entryId}-${device}-${version}`}
        src={source}
        title={`${preset.label} preview`}
        width={preset.width}
      />
    </Container>
  );
};

const getDeviceClassName = (device: FixedDevice, compact: boolean): string => {
  const deviceClassNames: Record<FixedDevice, string> = {
    [DEVICE.MOBILE]: styles.mobile ?? "",
    [DEVICE.TABLET]: styles.tablet ?? "",
    [DEVICE.DESKTOP]: styles.desktop ?? "",
    [DEVICE.LARGE]: styles.large ?? "",
  };
  const deviceClassName = deviceClassNames[device];
  const compactClassName = getCompactClassName(compact);
  return `${deviceClassName} ${compactClassName}`;
};

const getCompactClassName = (compact: boolean): string => {
  if (compact) return styles.compact ?? "";
  return "";
};
