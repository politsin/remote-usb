import os from "node:os";
import { runCommand } from "./command.js";
import { NetworkInterfaceState, NetworkState } from "./models.js";

interface NmcliEntry {
  connection: string;
  device: string;
  state: string;
  type: string;
}

export async function getNetworkState(): Promise<NetworkState> {
  const addressesText = await withFallback(
    runCommand("ip", ["-brief", "address"]),
  );
  const routeText = await withFallback(runCommand("ip", ["route"]));
  const dnsText = await withFallback(runCommand("cat", ["/etc/resolv.conf"]));
  const nmcliText = await withFallback(
    runCommand("nmcli", [
      "-t",
      "-f",
      "DEVICE,TYPE,STATE,CONNECTION",
      "device",
      "status",
    ]),
  );
  const ssidText = await withFallback(runCommand("iwgetid", []));

  const connections = parseNmcliEntries(nmcliText);
  const activeEntries = parseInterfaceLines(addressesText, connections);
  const defaultRoute = parseDefaultRoute(routeText);

  return {
    defaultGateway: defaultRoute.gateway,
    defaultInterface: defaultRoute.device,
    dnsServers: parseDnsServers(dnsText),
    hostname: os.hostname(),
    interfaces: activeEntries,
    ssid: parseSsid(ssidText),
  };
}

async function withFallback(command: Promise<string>): Promise<string> {
  try {
    return await command;
  } catch {
    return "";
  }
}

function parseInterfaceLines(
  input: string,
  connections: Map<string, NmcliEntry>,
): NetworkInterfaceState[] {
  const entries: NetworkInterfaceState[] = input
    .split("\n")
    .map((line: string) => line.trim())
    .filter((line: string) => line.length > 0 && !line.startsWith("lo"))
    .map((line: string): NetworkInterfaceState => {
      const parts = line.split(/\s+/);
      const device = parts[0] ?? "";
      const state = parts[1] ?? "";
      const addresses = parts.slice(2);
      const connection = connections.get(device);

      return {
        addresses: addresses.map((address: string) => ({
          cidr: address,
          family: address.includes(":") ? "inet6" : "inet",
          label: address.includes(":") ? "IPv6" : "IPv4",
        })),
        connection: connection?.connection ?? "",
        device,
        state,
        type: connection?.type ?? "",
      };
    });

  return entries.filter(
    (item: NetworkInterfaceState) => item.device.length > 0,
  );
}

function parseNmcliEntries(input: string): Map<string, NmcliEntry> {
  const entries = new Map<string, NmcliEntry>();

  for (const rawLine of input.split("\n")) {
    const line = rawLine.trim();

    if (line.length === 0) {
      continue;
    }

    const [device = "", type = "", state = "", connection = ""] =
      line.split(":");
    entries.set(device, { connection, device, state, type });
  }

  return entries;
}

function parseDefaultRoute(input: string): { device: string; gateway: string } {
  const line = input
    .split("\n")
    .map((item: string) => item.trim())
    .find((item: string) => item.startsWith("default via "));

  if (line === undefined) {
    return { device: "", gateway: "" };
  }

  const gatewayMatch = line.match(/^default via ([^\s]+)/);
  const deviceMatch = line.match(/\sdev\s([^\s]+)/);

  return {
    device: deviceMatch?.[1] ?? "",
    gateway: gatewayMatch?.[1] ?? "",
  };
}

function parseDnsServers(input: string): string[] {
  return input
    .split("\n")
    .map((line: string) => line.trim())
    .filter((line: string) => line.startsWith("nameserver "))
    .map((line: string) => line.replace("nameserver ", "").trim());
}

function parseSsid(input: string): string {
  const match = input.match(/ESSID:"([^"]+)"/);
  return match?.[1] ?? "";
}
