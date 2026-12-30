import tailwindcss from "@tailwindcss/vite";
import type { StorybookConfig } from "@storybook/react-vite";
import { mergeConfig } from "vite";

const config: StorybookConfig = {
	stories: ["../src/**/*.stories.@(ts|tsx)"],
	addons: ["@storybook/addon-themes"],
	framework: "@storybook/react-vite",
	viteFinal: (config) =>
		mergeConfig(config, {
			plugins: [tailwindcss()],
			resolve: { tsconfigPaths: true },
		}),
};

export default config;
