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
 const edited = page.waitForRequest((request) => request.method() === "PUT" && new URL(request.url()).pathname === "/api/v1/radio-stations/station-1");
 await radio.edit("Jazz FM", "Jazz Radio");
 expect((await edited).postDataJSON()).toEqual({ name: "Jazz Radio", stream_url: "https://example.com/live" });
 await expect(page.getByText("Jazz Radio")).toBeVisible();
 const deleted = page.waitForRequest((request) => request.method() === "DELETE" && new URL(request.url()).pathname === "/api/v1/radio-stations/station-1");
 await radio.remove("Jazz Radio");
 await deleted;
 await expect(page.getByText("No radio stations yet")).toBeVisible();
});
