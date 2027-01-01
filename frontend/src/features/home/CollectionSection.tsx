import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { SectionHeader } from "#/components/SectionHeader";
import { Button, buttonVariants } from "#/components/ui/button";
import { toastManager } from "#/components/ui/toaster";
import { CollectionArt } from "#/features/collections/CollectionArt";
import { CreateCollectionDialog } from "#/features/collections/CreateCollectionDialog";
import { collectionTypeInfo } from "#/features/collections/collection-types";
import { CollectionCoverError, useCreateCollection } from "#/hooks/queries";
import type { Collection, CreateCollectionInput } from "#/lib/api/collections";
import {
	MediaCard,
	mediaCardArtClassName,
	mediaCardClassName,
	mediaCardListClassName,
} from "./MediaCard";

export function CollectionSection({
	collections,
	isPending,
	isError,
	onRetry,
}: {
	collections: Collection[];
	isPending: boolean;
	isError: boolean;
	onRetry: () => void;
}) {
	const [open, setOpen] = useState(false);
	const [unfinished, setUnfinished] = useState<Collection>();
	const create = useCreateCollection();
	function submit(values: CreateCollectionInput, cover?: File) {
		create.mutate(
			{ values, cover, created: unfinished },
			{
				onError: (error) => {
					if (error instanceof CollectionCoverError)
						setUnfinished(error.collection);
					toastManager.add({
						type: "error",
						title:
							error instanceof CollectionCoverError
								? "Could not upload cover."
								: "Could not create collection.",
						description:
							error instanceof CollectionCoverError
								? `${collectionTypeInfo[error.collection.type].label} "${error.collection.name}" was created, but its cover could not be uploaded: ${error.message}`
								: error.message,
					});
				},
				onSuccess: () => setOpen(false),
			},
		);
	}
	return (
		<section aria-labelledby="collections-heading">
			<SectionHeader
				title="Your Collections"
				id="collections-heading"
				action={
					<Link
						to="/library"
						search={{ tab: "collections" }}
						aria-label="View all collections"
						className={buttonVariants({ variant: "ghost", size: "icon" })}
					>
						<ChevronRight />
					</Link>
				}
			/>
			{isPending ? (
				<div>
					<output className="sr-only">Loading collections...</output>
					<div aria-hidden="true" className={mediaCardListClassName}>
						{["one", "two", "three", "four"].map((i) => (
							<MediaCard.Skeleton key={i} />
						))}
					</div>
				</div>
			) : isError ? (
				<ErrorState
					size="compact"
					error="Could not load collections."
					title="Could not load collections"
					message="Please try again."
					action={
						<Button variant="outline" onClick={onRetry}>
							Try again
						</Button>
					}
				/>
			) : collections.length === 0 ? (
				<EmptyState
					size="compact"
					title="No collections yet"
					description="Create an album or a show to group your tracks."
					action={
						<Button
							onClick={() => {
								create.reset();
								setUnfinished(undefined);
								setOpen(true);
							}}
						>
							Add album or show
						</Button>
					}
				/>
			) : (
				<div className={mediaCardListClassName}>
					{collections.slice(0, 4).map((collection) => (
						<Link
							key={collection.id}
							to="/collections/$collectionId"
							params={{ collectionId: collection.id }}
							className={mediaCardClassName}
						>
							<MediaCard
								art={
									<CollectionArt
										collection={collection}
										className={mediaCardArtClassName}
									/>
								}
								title={collection.name}
								subtitle={collectionTypeInfo[collection.type].label}
							/>
						</Link>
					))}
				</div>
			)}
			<CreateCollectionDialog
				open={open}
				onOpenChange={setOpen}
				onSubmit={submit}
				isSubmitting={create.isPending}
				isRetry={!!unfinished}
			/>
		</section>
	);
}
