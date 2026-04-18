import fs from "node:fs";
import path from "node:path";

export interface ClientPresence {
  attachedBusIds: string[];
  clientId: string;
  clientName: string;
  clientPlatform: string;
  hostname: string;
  lastError: string;
  lastSeenAt: string;
}

interface StoreFile {
  assignments: Record<string, string>;
  clients: Record<string, ClientPresence>;
  generation: number;
}

export interface ApplyAssignmentsResult {
  assignments: Record<string, string>;
  generation: number;
}

export class ClientStore {
  private readonly filePath: string;

  public constructor(filePath: string) {
    this.filePath = filePath;
  }

  public getAssignments(): Record<string, string> {
    return { ...this.read().assignments };
  }

  public getGeneration(): number {
    return this.read().generation;
  }

  public getClients(): ClientPresence[] {
    return Object.values(this.read().clients);
  }

  public pruneClients(maxAgeMs: number, now: Date = new Date()): {
    changed: boolean;
    generation: number;
    removedClientIds: string[];
  } {
    if (!Number.isFinite(maxAgeMs) || maxAgeMs <= 0) {
      return {
        changed: false,
        generation: this.read().generation,
        removedClientIds: [],
      };
    }

    const state = this.read();
    const removedClientIds = Object.values(state.clients)
      .filter((client) => isExpiredClient(client, maxAgeMs, now))
      .map((client) => client.clientId);

    if (removedClientIds.length === 0) {
      return {
        changed: false,
        generation: state.generation,
        removedClientIds: [],
      };
    }

    const removedClientIdSet = new Set(removedClientIds);
    state.clients = Object.fromEntries(
      Object.entries(state.clients).filter(([clientId]) => !removedClientIdSet.has(clientId)),
    );
    state.assignments = Object.fromEntries(
      Object.entries(state.assignments).filter(
        ([, clientId]) => !removedClientIdSet.has(clientId),
      ),
    );
    state.generation += 1;
    this.write(state);

    return {
      changed: true,
      generation: state.generation,
      removedClientIds: removedClientIds.sort((left, right) => left.localeCompare(right)),
    };
  }

  public applyAssignments(nextAssignments: Record<string, string>): ApplyAssignmentsResult {
    const state = this.read();
    const normalized = normalizeAssignments(nextAssignments);

    if (!assignmentsEqual(state.assignments, normalized)) {
      state.assignments = normalized;
      state.generation += 1;
      this.write(state);
    }

    return {
      assignments: { ...state.assignments },
      generation: state.generation,
    };
  }

  public updateHeartbeat(client: ClientPresence): {
    assignedBusIds: string[];
    generation: number;
  } {
    const state = this.read();
    state.clients[client.clientId] = {
      ...client,
      attachedBusIds: normalizeBusIDs(client.attachedBusIds),
      lastSeenAt: client.lastSeenAt,
    };
    this.write(state);

    return {
      assignedBusIds: assignedBusIDsForClient(state.assignments, client.clientId),
      generation: state.generation,
    };
  }

  public removeClient(clientId: string): void {
    const state = this.read();
    if (!(clientId in state.clients)) {
      return;
    }
    delete state.clients[clientId];
    this.write(state);
  }

  private read(): StoreFile {
    ensureParentDir(this.filePath);

    try {
      const raw = fs.readFileSync(this.filePath, "utf8");
      const parsed = JSON.parse(raw) as Partial<StoreFile>;
      return {
        assignments: normalizeAssignments(parsed.assignments ?? {}),
        clients: normalizeClients(parsed.clients ?? {}),
        generation:
          typeof parsed.generation === "number" && Number.isFinite(parsed.generation)
            ? parsed.generation
            : 1,
      };
    } catch (error: unknown) {
      if (isMissingFileError(error)) {
        const initial: StoreFile = {
          assignments: {},
          clients: {},
          generation: 1,
        };
        this.write(initial);
        return initial;
      }

      throw error;
    }
  }

  private write(state: StoreFile): void {
    ensureParentDir(this.filePath);
    fs.writeFileSync(this.filePath, `${JSON.stringify(state, null, 2)}\n`, "utf8");
  }
}

function ensureParentDir(filePath: string): void {
  fs.mkdirSync(path.dirname(filePath), { recursive: true });
}

function normalizeAssignments(input: Record<string, string>): Record<string, string> {
  return Object.fromEntries(
    Object.entries(input)
      .map(([busid, clientId]) => [busid.trim(), clientId.trim()] as const)
      .filter(([busid, clientId]) => busid.length > 0 && clientId.length > 0)
      .sort(([left], [right]) => left.localeCompare(right)),
  );
}

function normalizeClients(input: Record<string, ClientPresence>): Record<string, ClientPresence> {
  return Object.fromEntries(
    Object.entries(input)
      .map(([clientId, client]) => [
        clientId.trim(),
        {
          attachedBusIds: normalizeBusIDs(client.attachedBusIds ?? []),
          clientId: clientId.trim(),
          clientName: client.clientName ?? "",
          clientPlatform: client.clientPlatform ?? "",
          hostname: client.hostname ?? "",
          lastError: client.lastError ?? "",
          lastSeenAt: client.lastSeenAt ?? new Date(0).toISOString(),
        } satisfies ClientPresence,
      ] as const)
      .filter(([clientId]) => clientId.length > 0),
  );
}

function normalizeBusIDs(input: string[]): string[] {
  return [...new Set(input.map((item) => item.trim()).filter((item) => item.length > 0))].sort(
    (left, right) => left.localeCompare(right),
  );
}

function assignedBusIDsForClient(assignments: Record<string, string>, clientId: string): string[] {
  return Object.entries(assignments)
    .filter(([, assignedClientId]) => assignedClientId === clientId)
    .map(([busid]) => busid)
    .sort((left, right) => left.localeCompare(right));
}

function assignmentsEqual(
  left: Record<string, string>,
  right: Record<string, string>,
): boolean {
  return JSON.stringify(left) === JSON.stringify(right);
}

function isMissingFileError(error: unknown): boolean {
  return error instanceof Error && "code" in error && error.code === "ENOENT";
}

function isExpiredClient(client: ClientPresence, maxAgeMs: number, now: Date): boolean {
  const lastSeenAtMs = Date.parse(client.lastSeenAt);
  if (!Number.isFinite(lastSeenAtMs)) {
    return true;
  }

  return now.getTime() - lastSeenAtMs > maxAgeMs;
}
