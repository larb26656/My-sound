import { Link } from "@tanstack/react-router";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarBackButton } from "#/components/layout/AppBar";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { useCollection } from "#/hooks/queries";
import { isApiError } from "#/lib/api";
import { CollectionActions } from "./CollectionActions";
import { CollectionDetail } from "./CollectionDetail";
import { CollectionTracks } from "./CollectionTracks";

export function CollectionPage({ collectionId }: { collectionId: string }) {
  const collectionQuery = useCollection(collectionId);
  const { data: collection, error } = collectionQuery;
  const notFound = isApiError(error) && error.code === "NOT_FOUND";

  return (
    <>
      <AppBar
        title="Collection"
        persistent
        left={<AppBarBackButton to="/collections" />}
      />
      <PageContainer>
        {collectionQuery.isPending ? (
          <output className="block text-sm text-muted-foreground">
            Loading collection...
          </output>
        ) : notFound ? (
          <ErrorState
            error={error}
            illustration="search"
            title="Collection not found"
            message="This album or show may have been removed."
            action={
              <Button
                variant="outline"
                nativeButton={false}
                render={<Link to="/collections" />}
              >
                Back to collections
              </Button>
            }
          />
        ) : !collection ? (
          <ErrorState
            error={error ?? "Could not load collection."}
            title="Could not load collection"
            message="Please try again."
            action={
              <Button
                variant="outline"
                onClick={() => void collectionQuery.refetch()}
              >
                Try again
              </Button>
            }
          />
        ) : (
          <CollectionDetail
            collection={collection}
            actions={<CollectionActions collection={collection} />}
          >
            <CollectionTracks
              key={collection.id}
              collection={collection}
              pageRefreshFailed={collectionQuery.isError}
              pageRefreshing={collectionQuery.isFetching}
            />
          </CollectionDetail>
        )}
      </PageContainer>
    </>
  );
}
