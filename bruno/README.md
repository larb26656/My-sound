# Upload a track with Bruno

1. Open this collection in Bruno and select the Local environment.
2. Set `audioFilePath` to the absolute path of an audio file on your machine and `audioFilename` to its filename. The server accepts MP3, WAV, FLAC, Ogg, and MP4 audio.
3. Run **Login**, then **Create track**. Edit the title and artist in the create request as needed.
4. Run **Start audio upload**, **Upload audio file**, and **Confirm audio upload**, in that order. The requests pass the track ID, file ID, and upload URL between steps automatically. If Bruno does not resolve the file path variable in your version, select the file in the Upload audio file request's Body tab.
5. Use **Get track** to inspect the result. A successful confirmation makes the track ready.

The upload URL expires; run Start audio upload again if it expires before the file is sent. Run these requests in the same Bruno session so their runtime variables are available.

6. Run **Get audio URL**, then **Stream audio range**. The second request reads the first 32 bytes and should return `206 Partial Content`. Run **Get audio URL** again when the URL expires. The URL may be relative to `baseUrl` or an absolute storage URL.
