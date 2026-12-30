import type { Meta, StoryObj } from "@storybook/react-vite";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "./tabs";

const meta = {
	title: "UI/Tabs",
	component: Tabs,
	args: { defaultValue: "songs" },
} satisfies Meta<typeof Tabs>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Capsule: Story = {
	render: (args) => (
		<Tabs {...args}>
			<TabsList variant="capsule">
				<TabsTrigger value="songs">Songs</TabsTrigger>
				<TabsTrigger value="albums">Albums</TabsTrigger>
				<TabsTrigger value="artists">Artists</TabsTrigger>
			</TabsList>
			<TabsContent value="songs">Your songs appear here.</TabsContent>
			<TabsContent value="albums">Your albums appear here.</TabsContent>
			<TabsContent value="artists">Your artists appear here.</TabsContent>
		</Tabs>
	),
};
