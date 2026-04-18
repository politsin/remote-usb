import { Request } from "express";
import { toErrorMessage } from "./command.js";
import { UsbAgentServerState, UsbAgentState } from "./models.js";

export class AgentApi {
  public constructor(private readonly baseUrl: string) {}

  public async getDevices(): Promise<UsbAgentState> {
    return this.fetchJSON<UsbAgentState>("/api/v1/devices");
  }

  public async getServerState(): Promise<UsbAgentServerState> {
    return this.fetchJSON<UsbAgentServerState>("/api/v1/server");
  }

  public async shareDevice(busid: string): Promise<void> {
    await this.postJSON("/api/v1/export", { busid });
  }

  public async unshareDevice(busid: string): Promise<void> {
    await this.postJSON("/api/v1/unexport", { busid });
  }

  public async proxyRequest(request: Request): Promise<Response> {
    const url = new URL(request.originalUrl, this.baseUrl);
    const body =
      request.method === "GET" || request.body == null || Object.keys(request.body).length === 0
        ? undefined
        : JSON.stringify(request.body);
    const init: RequestInit = {
      method: request.method,
    };

    if (body !== undefined) {
      init.body = body;
      init.headers = {
        "Content-Type": "application/json",
      };
    }

    return fetch(url, init);
  }

  private async fetchJSON<T>(pathname: string): Promise<T> {
    const response = await fetch(new URL(pathname, this.baseUrl));

    if (!response.ok) {
      const body = (await response.json().catch(() => null)) as { error?: string } | null;
      throw new Error(body?.error ?? `Orange Pi agent returned ${response.status}.`);
    }

    return (await response.json()) as T;
  }

  private async postJSON(pathname: string, payload: unknown): Promise<void> {
    const response = await fetch(new URL(pathname, this.baseUrl), {
      body: JSON.stringify(payload),
      headers: {
        "Content-Type": "application/json",
      },
      method: "POST",
    });

    if (response.ok) {
      return;
    }

    const body = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(body?.error ?? `Orange Pi agent returned ${response.status}.`);
  }
}

export async function relayAgentResponse(response: Response): Promise<{
  body: unknown;
  status: number;
}> {
  const status = response.status;
  const body = (await response.json().catch(() => ({
    error: toErrorMessage(new Error(`Orange Pi agent returned ${status}.`)),
  }))) as unknown;

  return { body, status };
}
