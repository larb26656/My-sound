import type { ReactNode } from "react";
import { cn } from "#/lib/utils";

export function PageContainer({
	children,
	className,
}: {
	children: ReactNode;
	className?: string;
}) {
	return (
		<div
			className={cn("mx-auto max-w-6xl px-4 py-4 md:px-5 md:py-7", className)}
		>
			{children}
		</div>
	);
}
