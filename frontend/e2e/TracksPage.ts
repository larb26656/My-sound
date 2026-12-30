import type { Page } from "@playwright/test";

export class TracksPage {
 constructor(private readonly page: Page) {}
 playTrackButton(name: string) { return this.page.getByRole("button", { name: `Play ${name}` }); }
 async playTrack(name: string) { await this.playTrackButton(name).click(); }
}
