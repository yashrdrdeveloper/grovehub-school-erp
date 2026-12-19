import type React from "react";
import { ButtonLoadingIndicator } from "../buttonLoadingIndicator";
import { ButtonContentSlots } from "./components/buttonContentSlots";
import { BUTTON_CONTENT_SLOT } from "../../constants/button.contentSlot";
import {
  BUTTON_CONTENT_LOADING_CLASSES,
  BUTTON_CONTENT_LOADING_HIDDEN_CLASSES,
  BUTTON_CONTENT_LOADING_LABEL_CLASSES,
} from "./styles/buttonContent.classes";
import type { ButtonContentProps } from "./types/buttonContent.props";

export const ButtonContent: React.FC<ButtonContentProps> = (props) => {
  const { children, labelClassName, loading, prefix, suffix } = props;

  if (loading) {
    return (
      <span className={BUTTON_CONTENT_LOADING_CLASSES}>
        <span
          aria-hidden="true"
          className={BUTTON_CONTENT_LOADING_HIDDEN_CLASSES}
        >
          <ButtonContentSlots
            labelClassName={labelClassName}
            prefix={prefix}
            suffix={suffix}
          >
            {children}
          </ButtonContentSlots>
        </span>
        <ButtonLoadingIndicator className="absolute" />
        <span
          className={BUTTON_CONTENT_LOADING_LABEL_CLASSES}
          data-slot={BUTTON_CONTENT_SLOT.LABEL}
        >
          {children}
        </span>
      </span>
    );
  }

  return (
    <ButtonContentSlots
      labelClassName={labelClassName}
      prefix={prefix}
      suffix={suffix}
    >
      {children}
    </ButtonContentSlots>
  );
};
