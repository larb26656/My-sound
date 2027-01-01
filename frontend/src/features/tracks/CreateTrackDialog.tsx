import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { CoverPicker } from "#/components/CoverPicker";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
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
import {
	useConfirmTrackUpload,
	useCreateTrack,
	usePutTrackAudio,
	useStartTrackUpload,
} from "#/hooks/queries";
import { uploadCover } from "#/lib/api/covers";
import { trackKeys } from "#/lib/query-keys";

const schema = z.object({
	title: z.string().trim().min(1, "Please enter a title").max(200),
	artist: z.string().trim().min(1, "Please enter an artist").max(200),
	file: z.custom<File>(
		(value) => value instanceof File,
		"Choose an audio file",
	),
});
type FormValues = z.infer<typeof schema>;

export function CreateTrackDialog({
	open,
	onOpenChange,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}) {
	const form = useForm<FormValues>({
		resolver: zodResolver(schema),
		defaultValues: { title: "", artist: "" },
	});
	const createTrack = useCreateTrack();
	const startUpload = useStartTrackUpload();
	const putAudio = usePutTrackAudio();
	const confirmUpload = useConfirmTrackUpload();
	const [flowError, setFlowError] = useState<string>();
	const [cover, setCover] = useState<File>();
	const [coverUploading, setCoverUploading] = useState(false);
	const createdTrack = useRef<string | undefined>(undefined);
	const audioReady = useRef(false);
	const client = useQueryClient();
	const isSubmitting =
		coverUploading ||
		createTrack.isPending ||
		startUpload.isPending ||
		putAudio.isPending ||
		confirmUpload.isPending;

	useEffect(() => {
		if (open) {
			form.reset({ title: "", artist: "" });
			setFlowError(undefined);
			setCover(undefined);
			createdTrack.current = undefined;
			audioReady.current = false;
			createTrack.reset();
			startUpload.reset();
			putAudio.reset();
			confirmUpload.reset();
		}
	}, [
		open,
		form.reset,
		createTrack.reset,
		startUpload.reset,
		putAudio.reset,
		confirmUpload.reset,
	]);

	const onSubmit = async ({ title, artist, file }: FormValues) => {
		try {
			if (!createdTrack.current) {
				const track = await createTrack.mutateAsync({ title, artist });
				if (!track.id) throw new Error("Track was created without an ID");
				createdTrack.current = track.id;
			}
			const id = createdTrack.current;
			if (!audioReady.current) {
				const upload = await startUpload.mutateAsync({
					id,
					filename: file.name,
				});
				if (!upload.upload_url || !upload.file_id)
					throw new Error("Could not start audio upload");
				await putAudio.mutateAsync({ url: upload.upload_url, file });
				await confirmUpload.mutateAsync({ id, fileId: upload.file_id });
				audioReady.current = true;
			}
			if (cover) {
				setCoverUploading(true);
				await uploadCover("tracks", id, cover);
				await client.invalidateQueries({ queryKey: trackKeys.all });
			}
			onOpenChange(false);
		} catch (caught) {
			setFlowError(
				caught instanceof Error
					? caught.message
					: "Could not upload this track.",
			);
			// Mutation errors are shown below; React Hook Form keeps the dialog open.
		} finally {
			setCoverUploading(false);
		}
	};
	const error =
		flowError ??
		confirmUpload.error?.message ??
		putAudio.error?.message ??
		startUpload.error?.message ??
		createTrack.error?.message;

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Add track</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit(onSubmit)}
					noValidate
					className="space-y-4"
				>
					<CoverPicker
						file={cover}
						onChange={setCover}
						onRemove={() => setCover(undefined)}
						disabled={isSubmitting}
					/>
					<FieldGroup>
						{(["title", "artist"] as const).map((name) => (
							<Controller
								key={name}
								name={name}
								control={form.control}
								render={({ field, fieldState }) => (
									<Field data-invalid={fieldState.invalid}>
										<FieldLabel htmlFor={`track-${name}`}>
											{name === "title" ? "Title" : "Artist"}
										</FieldLabel>
										<Input
											{...field}
											id={`track-${name}`}
											maxLength={200}
											aria-invalid={fieldState.invalid}
										/>
										{fieldState.invalid && (
											<FieldError errors={[fieldState.error]} />
										)}
									</Field>
								)}
							/>
						))}
						<Controller
							name="file"
							control={form.control}
							render={({
								field: { onChange, value: _value, ...field },
								fieldState,
							}) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="track-audio">Audio file</FieldLabel>
									<Input
										{...field}
										id="track-audio"
										type="file"
										accept="audio/*"
										onChange={(event) => onChange(event.target.files?.[0])}
										aria-invalid={fieldState.invalid}
									/>
									{fieldState.invalid && (
										<FieldError errors={[fieldState.error]} />
									)}
								</Field>
							)}
						/>
					</FieldGroup>
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{error}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={isSubmitting}
							onClick={() => onOpenChange(false)}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={isSubmitting}>
							{isSubmitting ? "Uploading..." : "Add track"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
