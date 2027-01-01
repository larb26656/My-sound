import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { startUpdateChecks } from "./app-update";

describe("app update checks", () => {
	const reload = vi.fn();
	const fetchVersion = vi.fn();
	const storage = new Map<string, string>();
	let page: EventTarget;
	let app: EventTarget;

	beforeEach(() => {
		vi.useFakeTimers();
		storage.clear();
		reload.mockReset();
		fetchVersion.mockReset();
		page = Object.assign(new EventTarget(), { visibilityState: "visible" });
		app = Object.assign(new EventTarget(), {
			location: { reload },
			setInterval,
		});
		vi.stubGlobal("document", page);
		vi.stubGlobal("window", app);
		vi.stubGlobal("__BUILD_VERSION__", "current");
		vi.stubGlobal("fetch", fetchVersion);
		vi.stubGlobal("sessionStorage", {
			getItem: (key: string) => storage.get(key) ?? null,
			setItem: (key: string, value: string) => storage.set(key, value),
		});
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		vi.useRealTimers();
	});

	it("reloads once when a new build is available, including after a failed reload", async () => {
		fetchVersion.mockResolvedValue({
			ok: true,
			json: async () => ({ version: "new" }),
		});
		startUpdateChecks();
		await vi.waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
		startUpdateChecks();
		await vi.waitFor(() => expect(fetchVersion).toHaveBeenCalledTimes(2));
		await vi.runAllTicks();
		expect(reload).toHaveBeenCalledTimes(1);
	});

	it("checks again on return to the app after a network failure", async () => {
		fetchVersion.mockRejectedValueOnce(new Error("offline"));
		fetchVersion.mockResolvedValue({
			ok: true,
			json: async () => ({ version: "current" }),
		});
		startUpdateChecks();
		await vi.waitFor(() => expect(fetchVersion).toHaveBeenCalledTimes(1));
		await Promise.resolve();
		page.dispatchEvent(new Event("visibilitychange"));
		await vi.waitFor(() => expect(fetchVersion).toHaveBeenCalledTimes(2));
		expect(reload).not.toHaveBeenCalled();
	});
});
