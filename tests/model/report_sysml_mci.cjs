// Reproduce Inspect Model Metrics with the language server bundled by VS Code.
const { fork } = require("node:child_process");
const { readFileSync } = require("node:fs");
const { createRequire } = require("node:module");
const { homedir } = require("node:os");
const { join, resolve } = require("node:path");
const { pathToFileURL } = require("node:url");

async function report() {
    const root = resolve(__dirname, "../..");
    const [modelFile = join(root, "model/behaviour/workflows/UC01/UC01_workflow.sysml"),
        extensionDir = join(homedir(), ".vscode/extensions/jamied.sysml-v2-support-0.62.0")] =
        process.argv.slice(2);
    const manifest = join(resolve(extensionDir), "package.json");
    const load = createRequire(manifest);
    const extension = load(manifest);
    if (extension.publisher.toLowerCase() !== "jamied" || extension.name !== "sysml-v2-support") {
        throw new Error(`Expected the JamieD SysML v2 extension at ${extensionDir}`);
    }
    const server = join(resolve(extensionDir), "node_modules/sysml-v2-lsp/dist/server/server.js");
    const { version } = load(join(resolve(extensionDir), "node_modules/sysml-v2-lsp/package.json"));
    const { createMessageConnection, IPCMessageReader, IPCMessageWriter } = load("vscode-jsonrpc/node");
    const uri = pathToFileURL(resolve(modelFile)).href;
    const text = readFileSync(modelFile, "utf8");
    const child = fork(server, ["--node-ipc"], { stdio: ["ignore", "ignore", "inherit", "ipc"] });
    const rpc = createMessageConnection(new IPCMessageReader(child), new IPCMessageWriter(child));
    let timer;
    const failed = new Promise((_, reject) => {
        child.once("error", reject);
        child.once("exit", (code) => reject(new Error(`SysML language server exited with code ${code}`)));
        timer = setTimeout(() => reject(new Error("Timed out waiting for SysML model metrics")), 30000);
    });
    const parsed = new Promise((ready) => {
        rpc.onNotification("sysml/status", (status) => {
            if (status.uri === uri && status.state === "end") ready();
        });
    });
    rpc.listen();
    try {
        const measure = async () => {
            await rpc.sendRequest("initialize", {
                processId: process.pid, rootUri: pathToFileURL(root).href, capabilities: {},
            });
            await rpc.sendNotification("initialized", {});
            await rpc.sendNotification("textDocument/didOpen", {
                textDocument: { uri, languageId: "sysml", version: 1, text },
            });
            await parsed;
            return rpc.sendRequest("sysml/model", { textDocument: { uri }, scope: ["resolvedTypes"] });
        };
        const model = await Promise.race([measure(), failed]);
        const complexity = model.stats?.complexity;
        if (model.version !== 1 || !Number.isInteger(complexity?.complexityIndex)) {
            throw new Error("The language server did not return complexity for the opened model");
        }
        console.log(JSON.stringify({
            file: resolve(modelFile), extensionVersion: extension.version, serverVersion: version, ...complexity,
        }, null, 2));
    } finally {
        clearTimeout(timer);
        rpc.dispose();
        child.kill();
    }
}

report().catch((error) => {
    console.error(error.message);
    process.exitCode = 1;
});
