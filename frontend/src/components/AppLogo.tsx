import { cn } from "#/lib/utils";

export function AppLogo({ className }: { className?: string }) {
	return (
		<svg
			viewBox="234 228 556 568"
			fill="currentColor"
			role="img"
			aria-label="My Sound"
			className={cn("size-7 text-foreground", className)}
		>
			<rect x="234" y="408" width="76" height="208" rx="38" />
			<rect x="354" y="318" width="76" height="388" rx="38" />
			<rect x="474" y="228" width="76" height="568" rx="38" />
			<rect x="594" y="318" width="76" height="388" rx="38" />
			<rect x="714" y="408" width="76" height="208" rx="38" />
		</svg>
	);
}
