import { setupWorker } from "msw/browser";
import { radioHandlers } from "./radio-handlers";

export const worker = setupWorker(...radioHandlers());
