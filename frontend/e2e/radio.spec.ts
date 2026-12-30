import { expect, test } from "@playwright/test";
import { RadioPage } from "./RadioPage";


test("create, edit and delete a radio station", async ({ page }) => {
 const radio = new RadioPage(page);
 const loaded = page.waitForResponse((response) => response.request().method() === "GET" && new URL(response.url()).pathname === "/api/v1/radio-stations");
 await radio.open();
 expect((await loaded).status()).toBe(200);
 await expect(page.getByText("No radio stations yet")).toBeVisible();
 const created = page.waitForRequest((request) => request.method() === "POST" && request.url().includes("/api/v1/radio-stations"));
 await radio.create("Jazz FM", "https://example.com/live");
 expect((await created).postDataJSON()).toEqual({ name: "Jazz FM", stream_url: "https://example.com/live" });
 await expect(page.getByText("Jazz FM")).toBeVisible();
 await radio.edit("Jazz FM", "Jazz Radio");
 await expect(page.getByText("Jazz Radio")).toBeVisible();
 await radio.remove("Jazz Radio");
 await expect(page.getByText("No radio stations yet")).toBeVisible();
});
