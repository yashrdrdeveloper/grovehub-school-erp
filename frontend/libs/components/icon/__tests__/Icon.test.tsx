// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { UserRound } from "lucide-react";
import { BREAKPOINT_TYPE } from "../../../hooks/useBreakpoint";
import { ICON_SIZE, ICON_TYPE, Icon } from "../index";
import { getIconTemplateDeviceConfig } from "../templates/iconTemplate/helpers/deviceConfig/iconTemplate.deviceConfig";

afterEach(cleanup);

describe("Icon", () => {
  it("renders the supplied Lucide component with its requested size and accessible label", () => {
    render(<Icon icon={UserRound} label="Account" size={ICON_SIZE.SMALL} />);

    const icon = screen.getByRole("img", { name: "Account" });

    expect(icon).toHaveAttribute("width", "16");
    expect(icon).toHaveAttribute("height", "16");
    expect(icon).toHaveAttribute("fill", "none");
  });

  it("applies filled styling when requested", () => {
    render(<Icon icon={UserRound} iconType={ICON_TYPE.FILLED} label="Filled account" />);

    expect(screen.getByRole("img", { name: "Filled account" })).toHaveAttribute("fill", "currentColor");
  });

  it("hides decorative icons from assistive technology", () => {
    const { container } = render(<Icon icon={UserRound} />);

    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden", "true");
  });

  it("uses responsive size settings for each device configuration", () => {
    const mobileConfig = getIconTemplateDeviceConfig(BREAKPOINT_TYPE.MOBILE);
    const desktopConfig = getIconTemplateDeviceConfig(BREAKPOINT_TYPE.DESKTOP);

    expect(mobileConfig.sizeByIconSize[ICON_SIZE.MEDIUM]).toBe(18);
    expect(desktopConfig.sizeByIconSize[ICON_SIZE.MEDIUM]).toBe(20);
  });
});
