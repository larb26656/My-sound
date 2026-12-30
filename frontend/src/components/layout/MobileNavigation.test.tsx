// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import type { ComponentProps } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { MobileNavigation } from "./MobileNavigation";

const location = vi.hoisted(() => ({ pathname: "/" }));
vi.mock("@tanstack/react-router", () => ({
	useLocation: ({ select }: { select: (value: typeof location) => string }) =>
		select(location),
	Link: ({
		to,
		activeOptions: _activeOptions,
		...props
	}: ComponentProps<"a"> & { to: string; activeOptions?: unknown }) => (
		<a href={to} {...props} />
	),
}));

beforeEach(() => {
	location.pathname = "/";
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});
function scrollTo(y: number) {
	vi.stubGlobal("scrollY", y);
	fireEvent.scroll(window);
}

test("stays visible while scrolling", () => {
	render(<MobileNavigation />);

	scrollTo(100);
	expect(screen.getByRole("navigation").className).not.toContain("opacity-0");
	scrollTo(1400);
	expect(screen.getByRole("navigation").className).not.toContain(
		"translate-y-full",
	);
});

test("uses accessible names without visible labels and updates active destination", () => {
	const { rerender } = render(<MobileNavigation />);

	expect(
		screen.getByRole("link", { name: "Home" }).getAttribute("aria-current"),
	).toBe("page");
	expect(screen.getAllByRole("link")).toHaveLength(4);
	expect(
		screen.getByRole("link", { name: "Tracks" }).getAttribute("href"),
	).toBe("/tracks");
	expect(
		screen.getByRole("link", { name: "Playlists" }).getAttribute("href"),
	).toBe("/playlists");
	expect(screen.getByRole("link", { name: "Radio" }).getAttribute("href")).toBe(
		"/radio",
	);
	location.pathname = "/playlists";
	rerender(<MobileNavigation />);
	expect(
		screen
			.getByRole("link", { name: "Playlists" })
			.getAttribute("aria-current"),
	).toBe("page");
	expect(
		screen.getByRole("link", { name: "Collections" }).getAttribute("href"),
	).toBe("/collections");
	location.pathname = "/collections/one";
	rerender(<MobileNavigation />);
	expect(
		screen
			.getByRole("link", { name: "Collections" })
			.getAttribute("aria-current"),
	).toBe("page");
	location.pathname = "/settings";

	rerender(<MobileNavigation />);

	expect(screen.queryByText("Settings")).toBeNull();
	expect(
		screen.getByRole("link", { name: "Home" }).getAttribute("aria-current"),
	).toBeNull();
	expect(screen.getByRole("link", { name: "Home" }).getAttribute("href")).toBe(
		"/",
	);
});
