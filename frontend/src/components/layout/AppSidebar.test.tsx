// @vitest-environment jsdom
import {
	cleanup,
	screen,
	render as testingRender,
} from "@testing-library/react";
import type { ComponentProps } from "react";
import { afterEach, expect, test, vi } from "vitest";
import { AppSidebar } from "./AppSidebar";

vi.mock("@tanstack/react-router", () => ({
	useRouterState: ({
		select,
	}: {
		select: (state: { location: { pathname: string } }) => string;
	}) => select({ location: { pathname: "/" } }),
	Link: ({
		to,
		activeOptions: _activeOptions,
		children,
		...props
	}: ComponentProps<"a"> & { to: string; activeOptions?: unknown }) => (
		<a href={to} {...props}>
			{children}
		</a>
	),
}));

vi.mock("#/stores/theme", () => ({
	useThemeStore: (
		select: (state: { theme: string; toggleTheme: () => void }) => unknown,
	) => select({ theme: "light", toggleTheme: () => undefined }),
}));

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

test("lists Home, Library, Radio and Settings in the menu", () => {
	testingRender(<AppSidebar />);

	const mainNav = screen.getByRole("navigation", { name: "Main navigation" });
	expect(mainNav.querySelectorAll("a")).toHaveLength(3);
	expect(screen.getByRole("link", { name: "Home" }).getAttribute("href")).toBe(
		"/",
	);
	expect(
		screen.getByRole("link", { name: "Library" }).getAttribute("href"),
	).toBe("/library");
	expect(screen.getByRole("link", { name: "Radio" }).getAttribute("href")).toBe(
		"/radio",
	);
	expect(
		screen.getByRole("link", { name: "Settings" }).getAttribute("href"),
	).toBe("/settings");
});
