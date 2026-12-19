import type { Meta, StoryObj } from "@storybook/react-vite";
import { House, Layers, Users } from "lucide-react";
import { Breadcrumb } from "../../breadcrumb/Breadcrumb";
import { Page } from "../../page";
import { Sidebar } from "../Sidebar";

const meta = { title: "Foundation/Compositions/Navigation layout", component: Sidebar, parameters: { layout: "fullscreen" } } satisfies Meta<typeof Sidebar>;
export default meta;
type Story = StoryObj<typeof meta>;

export const NavigationLayout: Story = { args: { label: "Primary navigation", items: [{ id: "overview", label: "Overview", href: "#overview", icon: House, current: true }, { id: "people", label: "People", href: "#people", icon: Users }, { id: "resources", label: "Resources", href: "#resources", icon: Layers }] }, render: (args) => <div className="flex min-h-96 border border-border bg-background"><div className="w-56"><Sidebar {...args} /></div><Page className="flex-1"><Page.Header title="A neutral page surface" description="Composition only; no product navigation or business data." /><Page.Body><Breadcrumb label="Breadcrumb" items={[{ label: "Workspace", href: "#workspace" }, { label: "Overview", current: true }]} /></Page.Body></Page></div> };
