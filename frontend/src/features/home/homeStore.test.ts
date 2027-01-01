import { expect, test } from "vitest";
import { normalizeHomePreferences } from "./homeStore";

test("adds Continue at the start of saved Home preferences", () => {
	expect(
		normalizeHomePreferences([
			{ id: "radio", visible: false },
			{ id: "collections", visible: true },
		]).map(({ id }) => id),
	).toEqual(["continue", "radio", "collections", "recent", "playlists"]);
});
