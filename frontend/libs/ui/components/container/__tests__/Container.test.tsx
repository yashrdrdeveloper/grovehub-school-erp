// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { CONTAINER_TYPE, CONTAINER_WIDTH, Container } from "../index";
import { BREAKPOINT_TYPE } from "../../../../hooks/constants/breakpoint.type";
import { getContainerTemplateDeviceConfig } from "../templates/containerTemplate/helpers/deviceConfig/containerTemplate.deviceConfig";

afterEach(cleanup);

describe("Container", () => {
  it("uses full width by default", () => {
    render(<Container>Page content</Container>);

    expect(screen.getByText("Page content")).toHaveClass("max-w-none");
  });

  it("supports the full width option and caller classes", () => {
    render(<Container className="rounded-lg" width={CONTAINER_WIDTH.FULL}>Full width content</Container>);

    expect(screen.getByText("Full width content")).toHaveClass("max-w-none", "rounded-lg");
  });

  it("renders the flex layout from Container props", () => {
    render(<Container align="center" direction="column" gap="sm" type={CONTAINER_TYPE.FLEX}>Flex content</Container>);

    expect(screen.getByText("Flex content")).toHaveClass("flex", "flex-col", "items-center", "gap-2");
  });

  it("renders grid and stack layouts from Container props", () => {
    const { rerender } = render(<Container columns={3} type={CONTAINER_TYPE.GRID}>Grid content</Container>);

    expect(screen.getByText("Grid content")).toHaveClass("grid", "grid-cols-1", "lg:grid-cols-3", "gap-3");

    rerender(<Container gap="xs" type={CONTAINER_TYPE.STACK}>Stack content</Container>);
    expect(screen.getByText("Stack content")).toHaveClass("flex", "flex-col", "gap-1");
  });

  it("renders a semantic section when requested", () => {
    render(<Container label="Account details" type={CONTAINER_TYPE.SECTION}>Section content</Container>);

    expect(screen.getByRole("region", { name: "Account details" })).toHaveTextContent("Section content");
  });

  it("keeps named widths full on mobile and applies width limits at larger breakpoints", () => {
    const mobileConfig = getContainerTemplateDeviceConfig(BREAKPOINT_TYPE.MOBILE);
    const tabletConfig = getContainerTemplateDeviceConfig(BREAKPOINT_TYPE.TABLET);
    const desktopConfig = getContainerTemplateDeviceConfig(BREAKPOINT_TYPE.DESKTOP);

    expect(mobileConfig.widthClassNames[CONTAINER_WIDTH.SMALL]).toBe("max-w-none");
    expect(tabletConfig.widthClassNames[CONTAINER_WIDTH.SMALL]).toBe("max-w-2xl");
    expect(tabletConfig.widthClassNames[CONTAINER_WIDTH.LARGE]).toBe("max-w-none");
    expect(desktopConfig.widthClassNames[CONTAINER_WIDTH.LARGE]).toBe("max-w-7xl");
    expect(desktopConfig.widthClassNames[CONTAINER_WIDTH.FULL]).toBe("max-w-none");
  });
});
