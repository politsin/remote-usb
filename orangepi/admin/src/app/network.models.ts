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
