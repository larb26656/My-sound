import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import ReactDOM from "react-dom/client";
import { Toaster } from "./components/ui/toaster";
import { startUpdateChecks } from "./lib/app-update";
import { getRouter } from "./router";
import { initializeTheme } from "./stores/theme";

if (import.meta.env.VITE_MSW === "true") {
	const { worker } = await import("./test/browser");
	await worker.start({ onUnhandledRequest: "error" });
}

initializeTheme();
if (import.meta.env.PROD) startUpdateChecks();

const router = getRouter();
const queryClient = new QueryClient({
	defaultOptions: {
		queries: {
			retry: false,
		},
	},
});

const rootElement = document.getElementById("app");
if (!rootElement) throw new Error("App root element not found");

if (!rootElement.innerHTML) {
	const root = ReactDOM.createRoot(rootElement);
	root.render(
		<QueryClientProvider client={queryClient}>
			<RouterProvider router={router} />
			<Toaster />
		</QueryClientProvider>,
	);
}
