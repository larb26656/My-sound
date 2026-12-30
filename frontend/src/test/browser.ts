import { setupWorker } from "msw/browser";
import { libraryHandlers } from "./library-handlers";
import { radioHandlers } from "./radio-handlers";

export const worker = setupWorker(...radioHandlers(), ...libraryHandlers());
