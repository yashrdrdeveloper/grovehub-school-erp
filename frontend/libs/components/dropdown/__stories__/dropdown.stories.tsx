import type { Meta, StoryObj } from "@storybook/react-vite";
import { Dropdown } from "../Dropdown";
import { Button, BUTTON_VARIANT } from "../../button";
import { CONTROL_SIZE } from "../../constants/controlSize";

const meta = {
  title: "Foundation/Components/Dropdown",
  component: Dropdown,
  tags: ["autodocs"],
} satisfies Meta<typeof Dropdown>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    trigger: <Button size={CONTROL_SIZE.SM} variant={BUTTON_VARIANT.OUTLINE}>More</Button>,
    label: "More actions",
    actions: [{ id: "edit", label: "Edit", onSelect: () => undefined }, { id: "remove", label: "Remove", destructive: true, onSelect: () => undefined }],
  } };
