export type ControlType = "bool" | "int" | "menu";

export interface CameraMenuOption {
  label: string;
  value: number;
}

export interface CameraControl {
  defaultValue: number;
  inactive: boolean;
  label: string;
  max?: number;
  min?: number;
  name: string;
  options: CameraMenuOption[];
  step?: number;
  type: ControlType;
  value: number;
}

export interface CameraFormatVariant {
  fps: number;
  height: number;
  pixelFormat: string;
  width: number;
}

export interface CameraDevice {
  id: string;
  label: string;
}

export interface CameraState {
  accessMode: "browser" | "server";
  busInfo: string;
  cardType: string;
  controls: CameraControl[];
  currentFormat: CameraFormatVariant | null;
  device: string;
  devices: CameraDevice[];
  driver: string;
  formats: CameraFormatVariant[];
  formatsSupported: boolean;
  controlsSupported: boolean;
  platform: string;
  selectedDeviceId: string;
  serial: string;
  streamsSupported: boolean;
}

export interface CameraBody {
  deviceId?: string;
  fps?: number;
  height?: number;
  name?: string;
  pixelFormat?: string;
  value?: number;
  width?: number;
}

export interface NetworkAddress {
  cidr: string;
  family: "inet" | "inet6";
  label: string;
}

export interface NetworkInterfaceState {
  addresses: NetworkAddress[];
  connection: string;
  device: string;
  state: string;
  type: string;
}

export interface NetworkState {
  defaultGateway: string;
  defaultInterface: string;
  dnsServers: string[];
  hostname: string;
  interfaces: NetworkInterfaceState[];
  ssid: string;
}

export interface StreamProfile {
  enabled: boolean;
  fps: number;
  id: string;
  label: string;
  outputFps: number;
  pixelFormat: string;
  url: string;
  width: number;
  height: number;
}

export interface StreamState {
  profiles: StreamProfile[];
}

export interface DistanceSample {
  near: boolean;
  rawHigh: number;
  rawLow: number;
  timestamp: string;
  valid: boolean;
  value: number;
}

export interface DistanceState {
  compactHistory: DistanceCompactHistoryState;
  error: string;
  latest: DistanceSample | null;
  logic: DistanceLogicRuntimeState;
  sampleIntervalMs: number;
  samples: DistanceSample[];
  snapshotExtension: string;
  snapshotMimeType: string;
  snapshots: DistanceSnapshotEvent[];
  sensorLabel: string;
  source: string;
  status: "idle" | "online" | "error";
  transport: "poll" | "sse";
  unit: string;
  updatedAt: string | null;
  windowMs: number;
}

export interface DistanceSnapshotFrame {
  capturedAt: string;
  eventSequence: number;
  id: string;
  imageUrl: string;
  offsetMs: number;
  sequence: number;
  value: number;
}

export interface DistanceSnapshotEvent {
  capturedAt: string;
  eventSequence: number;
  frames: DistanceSnapshotFrame[];
  sampleTimestamp: string;
  triggerSource: "auto" | "manual";
  value: number;
}

export interface DistanceSensorConfig {
  address: string | null;
  alsConfig: number;
  bus: string | null;
  channel: "ps" | "als";
  mode: number;
  modeLabel: string;
  psConfig: number;
}

export interface DistanceSensorConfigBody {
  alsConfig?: number;
  mode?: number;
  psConfig?: number;
}

export interface DistanceTriggerConfigResult {
  address: string | null;
  appliedAt: string;
  bus: string | null;
  registers: Record<string, number>;
}

export interface DistanceLogicConfig {
  baselineValue?: number;
  cooldownMs?: number;
  medianWindowSeconds?: number;
  snapshotOffsetsMs?: number[];
  triggerDelta?: number;
  useMedianBaseline?: boolean;
}

export interface DistanceLogicConfigState {
  baselineValue: number;
  cooldownMs: number;
  medianWindowSeconds: number;
  snapshotOffsetsMs: number[];
  triggerDelta: number;
  useMedianBaseline: boolean;
}

export interface DistanceLogicRuntimeState {
  baselineSource: "manual" | "median";
  currentBaselineValue: number | null;
  currentMedianValue: number | null;
  currentTriggerValue: number | null;
  medianWindowSeconds: number;
  triggerDelta: number;
  useMedianBaseline: boolean;
}

export interface DistanceHistory {
  compactHistory: DistanceCompactHistoryState;
  count: number;
  from: string | null;
  latest: DistanceSample | null;
  samples: DistanceSample[];
  snapshotExtension: string;
  snapshotMimeType: string;
  snapshots: DistanceSnapshotEvent[];
  sampleIntervalMs: number;
  sensorLabel: string;
  source: string;
  status: "idle" | "online" | "error";
  to: string | null;
  unit: string;
  windowMs: number;
}

export interface DistanceCompactHistoryState {
  count: number;
  retentionMs: number;
  storageBytes: number;
  windowMs: number;
}

export interface I2cDevice {
  address: string;
  bus: string;
}

export interface I2cBusScan {
  bus: string;
  devices: I2cDevice[];
  name: string;
  rawTable: string[];
}

export interface I2cScanState {
  buses: I2cBusScan[];
  scannedAt: string;
}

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

export interface UsbAgentState {
  devices: UsbDeviceState[];
  server?: {
    lease_ttl_seconds: number;
    supports: string[];
    usbip_port: number;
  };
}

export interface UsbAgentServerState {
  server: {
    lease_ttl_seconds: number;
    supports: string[];
    usbip_port: number;
  };
  sessions: Array<{
    busid: string;
    client_id: string;
    client_name?: string;
    client_platform?: string;
    lease_id: string;
    expires_at: string;
  }>;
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
