import { homedir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";


import { loadConfig } from "../src/config.js";

describe("loadConfig", () => {
    it("uses safe defaults when nothing is set", () => {
        const config = loadConfig({});

        expect(config.port).toBe(4100);
        expect(config.host).toBe("127.0.0.1");
        expect(config.tmuxSocket).toBe("agentdeck");
        expect(config.home).toBe(join(homedir(), ".agentdeck"));
    });

    it("reads values from the environment", () => {
        const config = loadConfig({
            AGENTDECK_PORT: "5000",
            AGENTDECK_TMUX_SOCKET: "my_agents-1",
        });

        expect(config.port).toBe(5000);
        expect(config.tmuxSocket).toBe("my_agents-1");
    });

    it.each(["0", "99999", "abc", "41.5"])("rejects the port %s", (port) => {
        expect(() => loadConfig({ AGENTDECK_PORT: port })).toThrow(
            /Invalid AgentDeck configuration[\s\S]*AGENTDECK_PORT/,
        );
    });

    it.each(["bad socket!", "a.b", "a:b", ""])("rejects the socket name '%s'", (socket) => {
        expect(() => loadConfig({ AGENTDECK_TMUX_SOCKET: socket })).toThrow(
            /AGENTDECK_TMUX_SOCKET/,
        );
    });
});