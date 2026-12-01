
import { homedir } from "node:os";
import { join } from "node:path";
import { z } from "zod";

const envSchema = z.object({
    AGENTDECK_PORT: z.coerce
        .number()
        .int()
        .min(1)
        .max(65535)
        .default(4100),

    AGENTDECK_HOST: z.string()
        .min(1)
        .default("127.0.0.1"),

    AGENTDECK_HOME: z.string()
        .min(1)
        .default(join(homedir(), ".agentdeck")),

    AGENTDECK_TMUX_SOCKET: z.string()
        .regex(/^[a-zA-Z0-9_-]+$/)
        .default("agentdeck")
});

const result = envSchema.safeParse(process.env);

if (!result.success) {
    const errors = result.error.issues
        .map((issue) => {
            return `${issue.path.join(".")}: ${issue.message}`;
        })
        .join("\n");

    throw new Error(
        `Invalid AgentDeck configuration:\n${errors}`
    );
}

export const config = {
    port: result.data.AGENTDECK_PORT,
    host: result.data.AGENTDECK_HOST,
    home: result.data.AGENTDECK_HOME,
    tmuxSocket: result.data.AGENTDECK_TMUX_SOCKET
};

export type AgentDeckConfig = typeof config;
