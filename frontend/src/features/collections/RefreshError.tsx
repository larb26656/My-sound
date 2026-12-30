import { Button } from "#/components/ui/button";

/** Warns that the data still shown may be out of date after a failed refresh. */
export function RefreshError({
	subject,
	retrying,
	onRetry,
}: {
	subject: string;
	retrying: boolean;
	onRetry: () => void;
}) {
	return (
		<div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-destructive/30 bg-destructive/5 py-2 pr-2 pl-4">
			<p
				role="alert"
				className="min-w-0 flex-1 basis-48 text-sm text-destructive"
			>
				Could not refresh {subject}. What you see may be out of date.
			</p>
			<Button variant="outline" size="sm" disabled={retrying} onClick={onRetry}>
				Try again
			</Button>
		</div>
	);
}
