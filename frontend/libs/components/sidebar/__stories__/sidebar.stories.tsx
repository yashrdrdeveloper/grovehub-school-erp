import type { Meta, StoryObj } from "@storybook/react-vite";
import { Sidebar } from "../Sidebar";
import { House, Users } from "lucide-react";

const meta = {
  title: "Foundation/Components/Sidebar",
  component: Sidebar,
  tags: ["autodocs"],
} satisfies Meta<typeof Sidebar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    label: "Primary navigation",
    items: [{"id": "overview", "label": "Overview", "href": "#overview", "icon": House, "current": true}, {"id": "people", "label": "People", "href": "#people", "icon": Users}],
  } };
