import { describe, expect, it } from "vitest";
import { getContrastColor } from "./contrast-color";

describe("getContrastColor", () => {
	it.each([
		["#ffffff", "#000000"],
		["#000000", "#ffffff"],
		["#c00000", "#ffffff"],
		["#ff0000", "#000000"],
		["#757575", "#ffffff"],
		["#767676", "#000000"],
		["#FFFFFF", "#000000"],
	])("chooses the higher contrast text for %s", (background, expected) => {
		expect(getContrastColor(background)).toBe(expected);
	});
	it("rejects invalid colors", () => {
		expect(() => getContrastColor("red")).toThrow();
		expect(() => getContrastColor("#fff")).toThrow();
	});
});
