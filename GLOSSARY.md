# Glossary

Terms used across the My Sound codebase. Use these words; avoid the listed synonyms.

## Session

One login of the **user** on a particular client. Owns rotating opaque refresh tokens; revocation ends it.

Avoid: login record, token grant.

## Access token

Short-lived HS256 JWT issued at login or refresh; identifies the user as its subject.

## Refresh token

Opaque credential stored only as a SHA-256 hash. Rotated on every use; reusing a replaced token revokes the whole Session.

## Migration

A Goose SQL file under `backend/migrations/` that moves the SQLite schema forward (or one step back).

## Module

A self-contained unit under `backend/internal/modules/` with `api`, `domain`, `repository`, `service`, and `adapter` packages. The public boundary for other modules is the `api` package.

## Bucket

A named collection of stored files that share a read access policy. My Sound uses the `public` and `private` Buckets.

## Object Key

The identifier chosen by the feature module for a storage location within a **Bucket**. The **Bucket** and **Object Key** together identify the location. Ready **Files** use Object Keys that include a verified extension.

## Public Bucket

The `public` **Bucket**, whose files anyone can read using their public URLs.

## Private Bucket

The `private` **Bucket**, whose files require a valid **Presigned Get URL** for a direct read.

## Presigned Put URL

A time-limited URL that grants its holder permission to upload to a specific file location in a **Bucket**.

## Presigned Get URL

A time-limited URL that grants its holder permission to read a specific file in a **Bucket**.

## File

An upload tracked by My Sound using a stable **File ID**. A pending **File** awaits verification, a ready **File** is available for a feature to use, and a rejected **File** failed verification.

## File ID

The stable identifier a feature uses to refer to a **File** in My Sound.

## Library

The Module that owns Tracks and Collections. Playlist and Playback read Track data through the Library API.

## Track
A piece of audio that can be added to a Playlist when it is ready.

## Collection
An Album or Show that groups Tracks. A Track belongs to at most one Collection.

## Playlist
An ordered collection of Tracks. A Track can appear in multiple Playlists, but only once in any one Playlist.
