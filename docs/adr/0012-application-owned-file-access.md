# Application-owned file access

My Sound owns the storage contract and will start with the local filesystem, with S3 as a future backend. A feature module such as Track authorizes upload requests and obtains a presigned PUT URL through an internal API. The browser sends the bytes to that URL. Public buckets provide direct read URLs, and presigned GET URLs grant temporary access to private files.

The File module owns file records and the transition from pending to ready. Its service stores file records in SQLite and delegates byte storage to a backend adapter. Feature modules own the relationship between their domain entities and ready files. This keeps the upload lifecycle consistent across features while allowing each feature to decide how a file is used.

Feature modules choose the bucket and object key in their own code. The File module validates and reserves the bucket and key when it creates a pending file. The key stays fixed after the URL is issued. Upload URLs can create an object but cannot overwrite it. Each deployment uses a single storage backend for all buckets, so public and private access follow the same backend configuration.

Feature modules can request PUT and GET URL lifetimes up to a configured maximum, with a default of 15 minutes. Expiration is checked when each request starts so an accepted transfer can finish. Feature modules can request a per-upload size limit up to the configured deployment ceiling, which defaults to 50 MiB. The upload handler enforces the applicable limit against the received bytes. A public URL serves a file only after it is ready. Local reads support HTTP byte ranges for both public and private files so clients can seek during playback.

After uploading, the browser asks Track to confirm the file. Track verifies that the upload was issued for that Track and calls the File module to verify the stored content. The ready state and Track attachment commit in the same SQLite transaction. If the commit fails, the file remains pending and its bytes are available for another confirmation attempt. A repeated confirmation for the same attached file succeeds.

A feature module can renew an expired upload URL for the same pending file and key if the object has not been stored. Pending uploads have a 24-hour confirmation window. At startup and once an hour, the File module cleans up expired records and any stored bytes after their upload URLs are no longer valid and active uploads have finished. The feature module supplies its file-type rule when requesting the first PUT URL. The File module stores the rule with the pending file and retains it across renewals. At confirmation it uses that rule to verify the stored content and records the original name, verified content type, and actual size.

The file-type rule contains the allowed media types and may name a feature-specific validator registered by the application. The persistent validator identifier lets confirmation use the same rule after a restart. Confirmation rejects content whose type cannot be verified under that rule.

Object keys are relative, slash-delimited names. Segments may contain spaces and Unicode. Empty segments, dot segments, and backslashes are invalid. Public URLs identify the file by its stable File ID. Local URLs are relative to the application origin under `/media/`. Clients use the returned URLs as issued, which also allows a backend to return absolute URLs.

For the local filesystem backend, the storage adapter issues PUT and private GET URLs with stateless HMAC capabilities bound to the HTTP operation, File ID, and expiry. The capability key is persisted with the local storage root so links survive process restarts; file state and access policy remain in SQLite. The local adapter validates capabilities in its own HTTP handler. Capability verification is not part of the storage contract because other backends may use provider-issued URLs and need no application handler.

Since PUT capability expirations are not stored in SQLite, cleanup waits the configured maximum URL lifetime after a pending file's confirmation deadline before deleting its metadata or bytes. Rejected file bytes can be removed immediately because their pending state prevents further uploads.

The Local PUT handler streams the raw request body and removes incomplete writes so the same URL can be retried. A file that fails content validation is rejected. Cleanup removes its bytes on the next run and keeps the rejection reason until the 24-hour window ends. Another upload uses a new File ID and object key. The first release supports creating, confirming, and reading files. Listing, deleting ready files, moving objects, and changing buckets remain future feature decisions.

An S3-compatible endpoint for local installations would expose a contract for external S3 clients. A My Sound-owned contract keeps its modules independent of backend-specific APIs and lets the local backend focus on My Sound's file access needs.
