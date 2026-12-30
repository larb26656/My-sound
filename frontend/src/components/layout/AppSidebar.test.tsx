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

test("lists Tracks, Playlists, Radio, Collections and Settings in the main menu", () => {
	testingRender(<AppSidebar />);

	const mainNav = screen.getByRole("navigation", { name: "Main navigation" });
	expect(mainNav.querySelectorAll("a")).toHaveLength(5);
	expect(
		screen.getByRole("link", { name: "Tracks" }).getAttribute("href"),
	).toBe("/tracks");

	expect(
		screen.getByRole("link", { name: "Playlists" }).getAttribute("href"),
	).toBe("/playlists");
	expect(screen.getByRole("link", { name: "Radio" }).getAttribute("href")).toBe(
		"/radio",
	);

	expect(
		screen.getByRole("link", { name: "Collections" }).getAttribute("href"),
	).toBe("/collections");

	const settings = screen.getByRole("link", { name: "Settings" });
	expect(settings.getAttribute("href")).toBe("/settings");
});
