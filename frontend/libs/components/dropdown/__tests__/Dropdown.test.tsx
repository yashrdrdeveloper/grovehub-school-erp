// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Button } from "../../button/Button";
import { BREAKPOINT_TYPE } from "../../../hooks/useBreakpoint";
import { Dropdown } from "../Dropdown";
import { DROPDOWN_PRESENTATION } from "../constants/dropdown.presentation";
import { getDropdownTemplateDeviceConfig } from "../templates/dropdownTemplate/helpers/deviceConfig/dropdownTemplate.deviceConfig";

afterEach(cleanup);

describe("Dropdown", () => {
  it("opens the action list in a 90-percent bottom sheet on mobile", () => {
    const onSelect = vi.fn();
    render(<Dropdown actions={[{ id: "edit", label: "Edit", onSelect }]} label="More actions" trigger={<Button>More</Button>} />);

    fireEvent.click(screen.getByRole("button", { name: "More" }));

    expect(screen.getByRole("dialog", { name: "More actions" })).toHaveClass("h-[90dvh]", "max-h-[90dvh]", "w-screen", "max-w-none");
    fireEvent.click(screen.getByRole("button", { name: "Edit" }));
    expect(onSelect).toHaveBeenCalledOnce();
    expect(screen.queryByRole("dialog", { name: "More actions" })).not.toBeInTheDocument();
  });

  it("uses the bottom sheet on tablet and the anchored menu on desktop", () => {
    const tabletConfig = getDropdownTemplateDeviceConfig(BREAKPOINT_TYPE.TABLET);
    const desktopConfig = getDropdownTemplateDeviceConfig(BREAKPOINT_TYPE.DESKTOP);

    expect(tabletConfig.presentation).toBe(DROPDOWN_PRESENTATION.BOTTOM_SHEET);
    expect(desktopConfig.presentation).toBe(DROPDOWN_PRESENTATION.MENU);
  });
});
