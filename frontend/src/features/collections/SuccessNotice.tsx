import { X } from "lucide-react";
import { Button } from "#/components/ui/button";

export function SuccessNotice({
	message,
	onDismiss,
}: {
	message: string;
	onDismiss: () => void;
}) {
	return (
		<div className="flex items-center justify-between gap-3 rounded-xl bg-muted py-2 pr-2 pl-4">
			<output className="min-w-0 text-sm break-words">{message}</output>
			<Button
				variant="ghost"
				size="icon-sm"
				aria-label="Dismiss"
				onClick={onDismiss}
			>
				<X />
			</Button>
		</div>
	);
}
