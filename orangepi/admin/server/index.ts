import express, { Request, Response } from "express";
import path from "node:path";
import { AgentApi, relayAgentResponse } from "./agent.js";
import { ClientPresence, ClientStore } from "./client-store.js";
import { toErrorMessage } from "./command.js";
import { getNetworkState } from "./network.js";
import {
  UsbAdminState,
  UsbAgentState,
  UsbClientState,
} from "./models.js";

const app = express();
const port = Number(process.env["PORT"] ?? 81);
const agentUrl = process.env["REMOTE_USB_AGENT_URL"] ?? "http://127.0.0.1:82";
const clientOfflineMs = Number(process.env["REMOTE_USB_CLIENT_OFFLINE_MS"] ?? 30000);
const clientRetentionMs = Number(
  process.env["REMOTE_USB_CLIENT_RETENTION_MS"] ?? 600000,
);
const stateFile =
  process.env["REMOTE_USB_ADMIN_STATE_FILE"] ??
  path.resolve(process.cwd(), "data", "remote-usb-admin-state.json");
const webRoot = path.resolve(process.cwd(), "dist/webcam/browser");
const streamRefreshMs = 3000;
const clientStore = new ClientStore(stateFile);
const agentApi = new AgentApi(agentUrl);

app.use(express.json());
app.use(express.static(webRoot));

app.get("/api/usb/state", async (_request: Request, response: Response) => {
  try {
    response.json(await getUsbAdminState());
  } catch (error: unknown) {
    response.status(500).json({ error: toErrorMessage(error) });
  }
});

app.post(
  "/api/usb/devices/:busid/share",
  async (request: Request<{ busid: string }>, response: Response) => {
    try {
      await agentApi.shareDevice(request.params.busid);
      response.json(await getUsbAdminState());
    } catch (error: unknown) {
      response.status(500).json({ error: toErrorMessage(error) });
    }
  },
);

app.post(
  "/api/usb/devices/:busid/unshare",
  async (request: Request<{ busid: string }>, response: Response) => {
    try {
      await agentApi.unshareDevice(request.params.busid);
      response.json(await getUsbAdminState());
    } catch (error: unknown) {
      response.status(500).json({ error: toErrorMessage(error) });
    }
  },
);

app.put("/api/usb/assignments", async (request: Request, response: Response) => {
  try {
    const assignments = normalizeAssignmentPayload(request.body);
    clientStore.applyAssignments(assignments);
    response.json(await getUsbAdminState());
  } catch (error: unknown) {
    response.status(400).json({ error: toErrorMessage(error) });
  }
});

app.post("/api/usb/clients/heartbeat", async (request: Request, response: Response) => {
  try {
    const heartbeat = normalizeHeartbeat(request.body);
    const result = clientStore.updateHeartbeat({
      attachedBusIds: heartbeat.attached_busids,
      clientId: heartbeat.client_id,
      clientName: heartbeat.client_name,
      clientPlatform: heartbeat.client_platform,
      hostname: heartbeat.hostname,
      lastError: heartbeat.last_error,
      lastSeenAt: new Date().toISOString(),
    });

    response.json({
      assigned_busids: result.assignedBusIds,
      generation: result.generation,
    });
  } catch (error: unknown) {
    response.status(400).json({ error: toErrorMessage(error) });
  }
});

app.all("/api/v1/devices", async (request: Request, response: Response) => {
  await proxyAgentRequest(request, response);
});

app.all("/api/v1/leases", async (request: Request, response: Response) => {
  await proxyAgentRequest(request, response);
});

app.all("/api/v1/server", async (request: Request, response: Response) => {
  await proxyAgentRequest(request, response);
});

app.get("/api/usb/stream", async (_request: Request, response: Response) => {
  try {
    response.setHeader("Cache-Control", "no-cache, no-transform");
    response.setHeader("Connection", "keep-alive");
    response.setHeader("Content-Type", "text/event-stream; charset=utf-8");
    response.flushHeaders();

    const pushState = async (): Promise<void> => {
      response.write("event: state\n");
      response.write(`data: ${JSON.stringify(await getUsbAdminState())}\n\n`);
    };

    await pushState();

    const interval = setInterval(() => {
      void pushState().catch((error: unknown) => {
        response.write("event: error\n");
        response.write(`data: ${JSON.stringify({ error: toErrorMessage(error) })}\n\n`);
      });
    }, streamRefreshMs);

    const heartbeat = setInterval(() => {
      response.write("event: ping\n");
      response.write(`data: ${Date.now()}\n\n`);
    }, 15000);

    response.on("close", () => {
      clearInterval(interval);
      clearInterval(heartbeat);
      response.end();
    });
  } catch (error: unknown) {
    response.status(500).json({ error: toErrorMessage(error) });
  }
});

app.get("/{*any}", (_request: Request, response: Response) => {
  response.sendFile(path.join(webRoot, "index.html"));
});

app.listen(port, "0.0.0.0", () => {
  console.log(`Remote USB admin listening on http://0.0.0.0:${port}`);
});

async function getUsbAdminState(): Promise<UsbAdminState> {
  clientStore.pruneClients(clientRetentionMs);
  const network = await getNetworkState();
  let devices = [] as UsbAgentState["devices"];
  let agentError = "";

  try {
    const agentState = await agentApi.getDevices();
    devices = agentState.devices;
    await agentApi.getServerState();
  } catch (error: unknown) {
    agentError = toErrorMessage(error);
  }

  devices = [...devices].sort((left, right) =>
    left.busid.localeCompare(right.busid),
  );
  const clients = hydrateClients(clientStore.getClients(), clientStore.getAssignments());
  const sharedDevices = devices.filter((device) => device.shared).length;

  return {
    agentUrl,
    agentError,
    assignments: clientStore.getAssignments(),
    clients,
    devices,
    generatedAt: new Date().toISOString(),
    generation: clientStore.getGeneration(),
    network,
    summary: {
      availableDevices: devices.length - sharedDevices,
      onlineClients: clients.filter((client) => client.online).length,
      totalClients: clients.length,
      sharedDevices,
      totalDevices: devices.length,
    },
  };
}

function hydrateClients(
  presence: ClientPresence[],
  assignments: Record<string, string>,
): UsbClientState[] {
  const now = Date.now();

  return presence
    .map((client) => ({
      assignedBusIds: assignedBusIDs(assignments, client.clientId),
      attachedBusIds: client.attachedBusIds,
      clientId: client.clientId,
      clientName: client.clientName,
      clientPlatform: client.clientPlatform,
      hostname: client.hostname,
      lastError: client.lastError,
      lastSeenAt: client.lastSeenAt,
      online: now - Date.parse(client.lastSeenAt) <= clientOfflineMs,
    }))
    .sort((left, right) => left.clientId.localeCompare(right.clientId));
}

function assignedBusIDs(assignments: Record<string, string>, clientId: string): string[] {
  return Object.entries(assignments)
    .filter(([, assignedClientId]) => assignedClientId === clientId)
    .map(([busid]) => busid)
    .sort((left, right) => left.localeCompare(right));
}

function normalizeAssignmentPayload(body: unknown): Record<string, string> {
  const assignments =
    isRecord(body) && isRecord(body["assignments"]) ? body["assignments"] : body;
  if (!isRecord(assignments)) {
    throw new Error("assignments payload must be an object");
  }

  const result: Record<string, string> = {};
  for (const [busid, value] of Object.entries(assignments)) {
    if (typeof value !== "string") {
      continue;
    }
    const trimmedBusID = busid.trim();
    const trimmedClientID = value.trim();
    if (trimmedBusID.length === 0 || trimmedClientID.length === 0) {
      continue;
    }
    result[trimmedBusID] = trimmedClientID;
  }
  return result;
}

function normalizeHeartbeat(body: unknown): {
  attached_busids: string[];
  client_id: string;
  client_name: string;
  client_platform: string;
  hostname: string;
  last_error: string;
} {
  if (!isRecord(body)) {
    throw new Error("heartbeat payload must be an object");
  }

  const clientID = stringField(body["client_id"]);
  if (clientID.length === 0) {
    throw new Error("client_id is required");
  }

  return {
    attached_busids: stringArrayField(body["attached_busids"]),
    client_id: clientID,
    client_name: stringField(body["client_name"]),
    client_platform: stringField(body["client_platform"]),
    hostname: stringField(body["hostname"]),
    last_error: stringField(body["last_error"]),
  };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function stringField(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

function stringArrayField(value: unknown): string[] {
  if (!Array.isArray(value)) {
    return [];
  }

  return [...new Set(value.filter((item): item is string => typeof item === "string").map((item) => item.trim()).filter(Boolean))].sort(
    (left, right) => left.localeCompare(right),
  );
}

async function proxyAgentRequest(request: Request, response: Response): Promise<void> {
  try {
    const agentResponse = await agentApi.proxyRequest(request);
    const { body, status } = await relayAgentResponse(agentResponse);
    response.status(status).json(body);
  } catch (error: unknown) {
    response.status(502).json({ error: toErrorMessage(error) });
  }
}
