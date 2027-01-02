import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { MarkdownEditor } from "#/components/MarkdownEditor";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { ToggleGroup, ToggleGroupItem } from "#/components/ui/toggle-group";
import { getTrackNote, putTrackNote } from "#/lib/api/tracks";
import { trackKeys } from "#/lib/query-keys";

export function TrackNoteDialog({
	id,
	onClose,
}: {
	id: string;
	onClose: () => void;
}) {
	const query = useQuery({
		queryKey: trackKeys.note(id),
		queryFn: () => getTrackNote(id),
	});
	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open) onClose();
			}}
		>
			<DialogContent className="flex h-[100dvh] max-h-[100dvh] max-w-none flex-col gap-4 overflow-hidden rounded-none pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))] sm:h-[min(42rem,calc(100dvh-2rem))] sm:max-h-[calc(100dvh-2rem)] sm:max-w-2xl sm:rounded-xl">
				<DialogHeader>
					<DialogTitle>Track note</DialogTitle>
					<DialogDescription>
						Read and edit this track's Markdown note.
					</DialogDescription>
				</DialogHeader>
				{query.isPending ? (
					<p>Loading note…</p>
				) : query.isError ? (
					<div role="alert">
						Could not load note.{" "}
						<Button variant="outline" onClick={() => void query.refetch()}>
							Try again
						</Button>
					</div>
				) : (
					<NoteContent
						id={id}
						content={query.data.content ?? ""}
						onClose={onClose}
					/>
				)}
			</DialogContent>
		</Dialog>
	);
}
function NoteContent({
	id,
	content,
	onClose,
}: {
	id: string;
	content: string;
	onClose: () => void;
}) {
	const [draft, setDraft] = useState(content);
	const [editing, setEditing] = useState(false);
	const [started, setStarted] = useState(false);
	const client = useQueryClient();
	const save = useMutation({
		mutationFn: () => putTrackNote(id, draft),
		onSuccess: async () => {
			await client.invalidateQueries({ queryKey: trackKeys.note(id) });
			onClose();
		},
	});
	return (
		<>
			<ToggleGroup
				aria-label="Note mode"
				variant="outline"
				spacing={0}
				value={[editing ? "edit" : "view"]}
				onValueChange={(values) => {
					if (values[0] === "edit") {
						setStarted(true);
						setEditing(true);
					}
					if (values[0] === "view") setEditing(false);
				}}
			>
				<ToggleGroupItem value="view">View</ToggleGroupItem>
				<ToggleGroupItem value="edit">Edit</ToggleGroupItem>
			</ToggleGroup>
			<div className="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-contain">
				{editing ? (
					<MarkdownEditor value={draft} onChange={setDraft} />
				) : draft ? (
					<div className="min-w-0 overflow-x-auto break-words [&_h1]:text-2xl [&_h1]:font-bold [&_h2]:text-xl [&_h2]:font-bold [&_h3]:text-lg [&_h3]:font-semibold [&_ul]:list-disc [&_ol]:list-decimal [&_ul]:pl-6 [&_ol]:pl-6 [&_a]:text-primary [&_a]:underline [&_pre]:overflow-x-auto">
						<ReactMarkdown remarkPlugins={[remarkGfm]}>{draft}</ReactMarkdown>
					</div>
				) : (
					<p className="text-muted-foreground">No note yet.</p>
				)}
			</div>
			{save.isError && (
				<p role="alert" className="text-destructive">
					Could not save note. Please try again.
				</p>
			)}
			<DialogFooter className="-mb-[max(1rem,env(safe-area-inset-bottom))] flex-row justify-end pb-[max(1rem,env(safe-area-inset-bottom))]">
				<Button variant="outline" disabled={save.isPending} onClick={onClose}>
					Cancel
				</Button>
				{started && (
					<Button disabled={save.isPending} onClick={() => save.mutate()}>
						{save.isPending ? "Saving…" : "Save"}
					</Button>
				)}
			</DialogFooter>
		</>
	);
}
