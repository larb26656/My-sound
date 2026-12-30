import type { Meta, StoryObj } from "@storybook/react-vite";
import { House, Library, Radio } from "lucide-react";
import { useState } from "react";
import { BottomNavigation } from "./BottomNavigation";

const meta = {
	title: "Components/BottomNavigation",
	component: BottomNavigation,
	parameters: { viewport: { defaultViewport: "mobile1" } },
} satisfies Meta<typeof BottomNavigation>;
export default meta;
type Story = StoryObj<typeof meta>;
const items = [
	{ label: "Home", Icon: House },
	{ label: "Library", Icon: Library },
	{ label: "Radio", Icon: Radio },
];
export const Links: Story = {
	render: () => (
		<BottomNavigation aria-label="Main navigation">
			{items.map(({ label, Icon }, index) => (
				<BottomNavigation.Item
					key={label}
					active={index === 0}
					render={
						// biome-ignore lint/a11y/useAnchorContent: Item supplies the link content.
						<a
							href={`#${label.toLowerCase()}`}
							aria-label={label}
							aria-current={index === 0 ? "page" : undefined}
						/>
					}
				>
					<Icon className="size-[18px]" aria-hidden="true" />
					<span>{label}</span>
				</BottomNavigation.Item>
			))}
		</BottomNavigation>
	),
};
function ButtonExample() {
	const [active, setActive] = useState(0);
	return (
		<BottomNavigation aria-label="Sections">
			{items.map(({ label, Icon }, index) => (
				<BottomNavigation.Item
					key={label}
					active={active === index}
					type="button"
					aria-pressed={active === index}
					onClick={() => setActive(index)}
				>
					<Icon className="size-[18px]" aria-hidden="true" />
					<span>{label}</span>
				</BottomNavigation.Item>
			))}
		</BottomNavigation>
	);
}
export const Buttons: Story = { render: () => <ButtonExample /> };
