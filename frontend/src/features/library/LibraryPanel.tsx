import type { ReactNode } from "react";
import { TabsContent } from "#/components/ui/tabs";

export function LibraryPanel({
	value,
	enabled,
	children,
}: {
	value: string;
	enabled: boolean;
	children: ReactNode;
}) {
	return enabled ? (
		<TabsContent value={value}>{children}</TabsContent>
	) : (
		children
	);
}
