import type React from "react";
import _map from "lodash/map";
import { ChevronDown } from "lucide-react";
import { Button, BUTTON_VARIANT } from "@groovehub/frontend-libs/components/button";
import { Dropdown } from "@groovehub/frontend-libs/components/dropdown";
import { Icon, ICON_SIZE } from "@groovehub/frontend-libs/components/icon";
import { DEVICE, DEVICE_PRESETS, DEVICE_SELECTOR_LABEL } from "../../constants/device";
import type { Device } from "../../constants/types/device";
import type { DropdownAction } from "@groovehub/frontend-libs/components/dropdown";
import type { DeviceSelectorProps } from "./types/deviceSelector.props";
import styles from "./styles/DeviceSelector.module.css";

const DEVICES = [DEVICE.RESPONSIVE, DEVICE.MOBILE, DEVICE.TABLET, DEVICE.DESKTOP, DEVICE.LARGE] as const;

export const DeviceSelector: React.FC<DeviceSelectorProps> = (props) => {
  const { onChange, value } = props;
  const actions = _map(DEVICES, (device) => getDeviceAction(device, onChange));
  const selectedLabel = getDeviceLabel(value);
  const trigger = (
    <Button
      aria-label={__("Preview size: {{device}}", { device: selectedLabel })}
      className={styles.trigger}
      size="sm"
      suffix={<Icon aria-hidden="true" icon={ChevronDown} size={ICON_SIZE.SMALL} />}
      type="button"
      variant={BUTTON_VARIANT.OUTLINE}
    >
      {selectedLabel}
    </Button>
  );

  return <Dropdown actions={actions} label={__("Choose preview size")} trigger={trigger} />;
};

const getDeviceAction = (device: Device, onChange: DeviceSelectorProps["onChange"]): DropdownAction => ({
  id: device,
  label: getDeviceOptionLabel(device),
  onSelect: () => onChange(device),
});

const getDeviceLabel = (device: Device): string => __(DEVICE_SELECTOR_LABEL[device]);

const getDeviceOptionLabel = (device: Device): string => {
  const label = getDeviceLabel(device);
  if (device === DEVICE.RESPONSIVE) return label;
  const preset = DEVICE_PRESETS[device];
  return `${label} · ${preset.width} × ${preset.height}`;
};
