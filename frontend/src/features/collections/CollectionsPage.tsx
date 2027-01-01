import { Plus } from "lucide-react";
import type { ReactNode } from "react";
import { useEffect, useRef, useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { InfiniteScroll, nextPageQuery } from "#/components/InfiniteScroll";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { toastManager } from "#/components/ui/toaster";
import { LibraryPanel } from "#/features/library/LibraryPanel";
import {
	CollectionCoverError,
	useCollections,
	useCreateCollection,
} from "#/hooks/queries";
import type { Collection, CreateCollectionInput } from "#/lib/api/collections";
import { CollectionRow } from "./CollectionRow";
import { CreateCollectionDialog } from "./CreateCollectionDialog";
import { collectionTypeInfo } from "./collection-types";

export function CollectionsPage({
	libraryTabs,
}: {
	libraryTabs?: ReactNode;
} = {}) {
	const [createOpen, setCreateOpen] = useState(false);
	// A Collection created by this dialog whose cover upload failed.
	const [unfinished, setUnfinished] = useState<Collection>();
	const collectionsQuery = useCollections();
	const createCollection = useCreateCollection();
	const collections =
		collectionsQuery.data?.pages.flatMap((page) => page.collections) ?? [];
	const lastRefreshError = useRef(0);
	const { errorUpdatedAt, isError, refetch } = collectionsQuery;

	useEffect(() => {
		if (
			collections.length === 0 ||
			!isError ||
			errorUpdatedAt === lastRefreshError.current
		)
			return;
		lastRefreshError.current = errorUpdatedAt;
		toastManager.add({
			type: "error",
			title: "Could not refresh collections.",
			description: "What you see may be out of date.",
			actionProps: { children: "Try again", onClick: () => void refetch() },
		});
	}, [collections.length, errorUpdatedAt, isError, refetch]);

	function openCreate() {
		createCollection.reset();
		setUnfinished(undefined);
		setCreateOpen(true);
	}

	function submit(values: CreateCollectionInput, cover?: File) {
		createCollection.mutate(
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
				onSuccess: () => {
					setCreateOpen(false);
				},
			},
		);
	}

	return (
		<>
			<AppBar
				title="Collections"
				persistent
				left={<AppMenuButton />}
				right={
					<AppBarButton aria-label="Create collection" onClick={openCreate}>
						<Plus />
					</AppBarButton>
				}
			/>
			{libraryTabs}
			<LibraryPanel value="collections" enabled={!!libraryTabs}>
				<PageContainer className="space-y-5 pt-3 sm:pt-5 md:py-10">
					{collectionsQuery.isPending ? (
						<div>
							<output className="sr-only">Loading collections...</output>
							<ul aria-hidden="true" className="space-y-2">
								{["one", "two", "three", "four", "five", "six"].map((i) => (
									<CollectionRow.Skeleton key={i} />
								))}
							</ul>
						</div>
					) : collectionsQuery.isLoadingError ? (
						<ErrorState
							error={collectionsQuery.error}
							title="Could not load collections"
							message="Please try again."
							action={
								<Button
									variant="outline"
									onClick={() => void collectionsQuery.refetch()}
								>
									Try again
								</Button>
							}
						/>
					) : collections.length === 0 ? (
						<EmptyState
							title="No collections yet"
							description="Create an album or a show to group your tracks."
							action={<Button onClick={openCreate}>Add album or show</Button>}
						/>
					) : (
						<InfiniteScroll next={nextPageQuery(collectionsQuery)}>
							<ul className="grid gap-2 sm:grid-cols-2">
								{collections.map((collection) => (
									<CollectionRow key={collection.id} collection={collection} />
								))}
							</ul>
						</InfiniteScroll>
					)}
				</PageContainer>
			</LibraryPanel>
			<CreateCollectionDialog
				open={createOpen}
				onOpenChange={setCreateOpen}
				onSubmit={submit}
				isSubmitting={createCollection.isPending}
				isRetry={!!unfinished}
			/>
		</>
	);
}
