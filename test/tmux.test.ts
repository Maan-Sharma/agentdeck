import { describe, expect, it } from "vitest";

import { createTmux, TmuxError } from "../src/tmux.js";

describe("tmux version", () => {
    it("returns a version string", async () => {
        const tmux = createTmux({ socket: "agentdeck-test" });

        expect(await tmux.version()).toMatch(/^tmux /);
    });

    it("explains clearly when tmux is not installed", async () => {
        const originalPath = process.env.PATH;
        process.env.PATH = "";

        try {
            const tmux = createTmux({ socket: "agentdeck-test" });

            await expect(tmux.version()).rejects.toThrow(/not installed/);
            await expect(tmux.version()).rejects.toBeInstanceOf(TmuxError);
        } finally {
            process.env.PATH = originalPath;
        }
    });
});