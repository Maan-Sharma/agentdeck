import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

export const TMUX_MISSING_MESSAGE =
    "tmux is not installed or not on your PATH. Install it (Ubuntu/WSL: sudo apt install tmux, " +
    "macOS: brew install tmux). On Windows, run AgentDeck inside WSL.";

export class TmuxError extends Error {
    readonly stderr: string;

    constructor(message: string, stderr: string = "", options?: ErrorOptions) {
        super(message, options);
        this.name = "TmuxError";
        this.stderr = stderr;
    }
}

export function createTmux({ socket }: { socket: string }) {
    // The only place that starts the tmux program. Every other function goes through here.
    async function run(args: string[]): Promise<string> {
        try {
            // -L <name> = a private tmux server called <name>.
            // execFile takes the arguments as an array, so no shell ever parses them.
            const { stdout } = await execFileAsync("tmux", ["-L", socket, ...args]);
            return stdout;
        } catch (error) {
            const e = error as { code?: unknown; stderr?: unknown };

            // ENOENT = the "tmux" program itself was not found.
            if (e.code === "ENOENT") {
                throw new TmuxError(TMUX_MISSING_MESSAGE, "", { cause: error });
            }

            const stderr = String(e.stderr ?? "").trim();
            throw new TmuxError(stderr || "tmux command failed", stderr, { cause: error });
        }
    }

    async function version(): Promise<string> {
        return (await run(["-V"])).trim();
    }

    return { version };
}