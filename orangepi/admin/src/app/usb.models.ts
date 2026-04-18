import { NetworkState } from "./network.models";

export interface UsbDeviceState {
  busid: string;
  description: string;
  lease?: {
    busid: string;
    client_id: string;
    client_name?: string;
    client_platform?: string;
    lease_id: string;
    expires_at: string;
  };
  product_id: string;
  shared: boolean;
  vendor_id: string;
}

export interface UsbClientState {
  assignedBusIds: string[];
  attachedBusIds: string[];
  clientId: string;
  clientName: string;
  clientPlatform: string;
  hostname: string;
  lastError: string;
  lastSeenAt: string;
  online: boolean;
}

export interface UsbAdminState {
  agentUrl: string;
  agentError: string;
  assignments: Record<string, string>;
  clients: UsbClientState[];
  devices: UsbDeviceState[];
  generatedAt: string;
  generation: number;
  network: NetworkState;
  summary: {
    availableDevices: number;
    onlineClients: number;
    totalClients: number;
    sharedDevices: number;
    totalDevices: number;
  };
}
