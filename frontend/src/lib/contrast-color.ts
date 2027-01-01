/** Choose black or white text with the higher WCAG contrast against a hex color. */
export function getContrastColor(background: string): "#000000" | "#ffffff" {
	if (!/^#[\da-f]{6}$/i.test(background)) {
		throw new Error("Expected a six-digit hex color.");
	}
	const channels = [1, 3, 5].map((offset) => {
		const value =
			Number.parseInt(background.slice(offset, offset + 2), 16) / 255;
		return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
	});
	const luminance =
		0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
	return (luminance + 0.05) / 0.05 >= 1.05 / (luminance + 0.05)
		? "#000000"
		: "#ffffff";
}
