import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { EditCoverDialog } from "#/components/EditCoverDialog";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import {
	Field,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import type { Track } from "#/lib/api/tracks";

const schema = z.object({
	title: z.string().trim().min(1, "Please enter a title"),
	artist: z.string().trim().min(1, "Please enter an artist"),
});
type Values = z.infer<typeof schema>;

export function EditTrackDialog({
	track,
	open,
	pending,
	error,
	onOpenChange,
	onSubmit,
}: {
	track?: Track;
	open: boolean;
	pending: boolean;
	error?: string;
	onOpenChange: (open: boolean) => void;
	onSubmit: (values: Values) => void;
}) {
	const form = useForm<Values>({
		resolver: zodResolver(schema),
		defaultValues: { title: "", artist: "" },
	});
	const [coverOpen, setCoverOpen] = useState(false);
	const id = track?.id;
	const title = track?.title ?? "";
	const artist = track?.artist ?? "";
	// Depending on these values keeps unsaved edits when only the cover changes.
	useEffect(() => {
		if (open && id) form.reset({ title, artist });
	}, [open, id, title, artist, form.reset]);
	const fallbackFrom =
		!track?.cover_url && track?.display_cover_url
			? track.collection?.name
			: undefined;

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Edit track</DialogTitle>
					<DialogDescription>
						Update the track title and artist.
					</DialogDescription>
				</DialogHeader>
				<form
					noValidate
					onSubmit={form.handleSubmit(onSubmit)}
					className="space-y-4"
				>
					<FieldGroup>
						<Controller
							name="title"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="track-title">Title</FieldLabel>
									<Input
										{...field}
										id="track-title"
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
						<Controller
							name="artist"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="track-artist">Artist</FieldLabel>
									<Input
										{...field}
										id="track-artist"
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
					</FieldGroup>
					<Button
						type="button"
						variant="outline"
						disabled={!track?.id}
						onClick={() => setCoverOpen(true)}
					>
						Edit cover
					</Button>
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={pending}
							onClick={() => onOpenChange(false)}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={pending}>
							{pending ? "Saving..." : "Save changes"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
			{track?.id && (
				<EditCoverDialog
					open={coverOpen}
					onOpenChange={setCoverOpen}
					entity="tracks"
					id={track.id}
					url={track.cover_url}
					hint={
						fallbackFrom &&
						`This track has no cover of its own and uses the cover of "${fallbackFrom}".`
					}
				/>
			)}
		</Dialog>
	);
}
