import type { ReactNode } from "react";

type SectionHeaderProps = {
	title: string;
	id: string;
	className?: string;
	action?: ReactNode;
	variant?: "default" | "subsection";
};

export function SectionHeader({
	title,
	id,
	className,
	action,
	variant = "default",
}: SectionHeaderProps) {
	const Heading = variant === "subsection" ? "h3" : "h2";
	return (
		<div
			className={`${variant === "default" ? "mb-3" : ""} flex items-center justify-between gap-3 ${className ?? ""}`}
		>
			<Heading
				id={id}
				className={
					variant === "subsection"
						? "text-base font-semibold"
						: "text-lg font-bold"
				}
			>
				{title}
			</Heading>
			{action}
		</div>
	);
}
