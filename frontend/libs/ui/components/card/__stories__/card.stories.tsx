import type { Meta, StoryObj } from "@storybook/react-vite";
import { Card, CARD_DENSITY, CARD_TYPE } from "../index";

const meta = {
  title: "Foundation/Components/Card",
  component: Card,
  tags: ["autodocs"],
} satisfies Meta<typeof Card>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Structured: Story = {
  args: {
    type: CARD_TYPE.STRUCTURED,
    header: "Account",
    title: "Profile",
    description: "Account details and preferences.",
    action: "Edit profile",
    content: "Card content stays grouped in a consistent surface.",
    footer: "Last updated today",
  },
};

export const Custom: Story = {
  args: {
    type: CARD_TYPE.CUSTOM,
    children: "Custom card content.",
  },
};

export const Compact: Story = {
  args: { children: "A compact card surface.", density: CARD_DENSITY.COMPACT },
};
