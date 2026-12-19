import type { Meta, StoryObj } from "@storybook/react-vite";
import { CONTAINER_TYPE, CONTAINER_WIDTH, Container } from "../index";

const meta = {
  title: "Foundation/Components/Container",
  component: Container,
  tags: ["autodocs"],
} satisfies Meta<typeof Container>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    children: "Content fills the available width with responsive page gutters.",
  },
};

export const Medium: Story = {
  args: {
    children: "A medium container stays fluid on mobile and is capped from tablet widths upward.",
    width: CONTAINER_WIDTH.MEDIUM,
  },
};

export const Flex: Story = {
  args: {
    align: "center",
    children: "Flex layout content",
    direction: "row",
    gap: "md",
    type: CONTAINER_TYPE.FLEX,
    wrap: true,
  },
};

export const Grid: Story = {
  args: {
    children: "Grid layout content",
    columns: 3,
    type: CONTAINER_TYPE.GRID,
  },
};

export const Stack: Story = {
  args: {
    children: "Stack layout content",
    gap: "sm",
    type: CONTAINER_TYPE.STACK,
  },
};

export const Section: Story = {
  args: {
    children: "Section content",
    label: "Example section",
    type: CONTAINER_TYPE.SECTION,
  },
};

export const FullWidth: Story = {
  args: {
    children: "Full width content with the standard page gutters.",
    width: CONTAINER_WIDTH.FULL,
  },
};
