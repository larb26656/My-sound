import { randomUUID } from "node:crypto";
import tailwindcss from "@tailwindcss/vite";
import { devtools } from "@tanstack/devtools-vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import viteReact from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";

const config = defineConfig(({ mode }) => {
	const env = loadEnv(mode, process.cwd(), "");
	const buildVersion = randomUUID();
	return {
		define: { __BUILD_VERSION__: JSON.stringify(buildVersion) },
		server: {
			host: "0.0.0.0",
			proxy: {
				"/api": env.VITE_API_PROXY_TARGET ?? "http://localhost:8080",
				"/media": env.VITE_API_PROXY_TARGET ?? "http://localhost:8080",
			},
		},
		resolve: { tsconfigPaths: true },
		plugins: [
			{
				name: "build-version",
				generateBundle() {
					this.emitFile({
						type: "asset",
						fileName: "version.json",
						source: JSON.stringify({ version: buildVersion }),
					});
				},
			},
			...(env.VITE_MSW === "true" ? [] : [devtools()]),
			tailwindcss(),
			tanstackRouter({ target: "react", autoCodeSplitting: true }),
			viteReact(),
		],
	};
});

export default config;
