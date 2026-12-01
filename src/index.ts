import { config } from "./config.js";

console.log("AgentDeck configuration loaded");

console.log({
    port: config.port,
    host: config.host,
    home: config.home,
    tmuxSocket: config.tmuxSocket
});