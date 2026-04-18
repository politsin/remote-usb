import { CommonModule } from "@angular/common";
import {
  Component,
  OnDestroy,
  OnInit,
  computed,
  inject,
  signal,
} from "@angular/core";
import { FormsModule } from "@angular/forms";
import { TuiButton } from "@taiga-ui/core";
import { TuiRoot } from "@taiga-ui/core/components/root";
import { TuiCardLarge, TuiHeader } from "@taiga-ui/layout";
import { finalize } from "rxjs";
import { AppTab } from "./app-tab";
import { NetworkAddress, NetworkInterfaceState } from "./network.models";
import { toRequestErrorMessage } from "./request-error";
import { UsbAdminState, UsbClientState, UsbDeviceState } from "./usb.models";
import { UsbService } from "./usb.service";

@Component({
  selector: "app-root",
  imports: [CommonModule, FormsModule, TuiButton, TuiCardLarge, TuiHeader, TuiRoot],
  templateUrl: "./app.component.html",
  styleUrl: "./app.component.scss",
})
export class AppComponent implements OnInit, OnDestroy {
  private readonly usbService = inject(UsbService);
  private stream: EventSource | null = null;

  protected readonly activeTab = signal<AppTab>("usb");
  protected readonly applyingAssignments = signal(false);
  protected readonly busyBusIds = signal<Record<string, boolean>>({});
  protected readonly draftAssignments = signal<Record<string, string>>({});
  protected readonly connected = signal(false);
  protected readonly error = signal("");
  protected readonly refreshing = signal(false);
  protected readonly state = signal<UsbAdminState | null>(null);

  protected readonly devices = computed(
    () => this.state()?.devices ?? [],
  );
  protected readonly hostname = computed(
    () => this.state()?.network.hostname ?? "orangepi",
  );
  protected readonly clients = computed(() => this.state()?.clients ?? []);
  protected readonly generatedAt = computed(() => {
    const timestamp = this.state()?.generatedAt;

    if (timestamp === undefined) {
      return "нет данных";
    }

    return new Date(timestamp).toLocaleTimeString("ru-RU");
  });
  protected readonly sharedCount = computed(
    () => this.state()?.summary.sharedDevices ?? 0,
  );
  protected readonly totalCount = computed(
    () => this.state()?.summary.totalDevices ?? 0,
  );
  protected readonly onlineClients = computed(
    () => this.state()?.summary.onlineClients ?? 0,
  );
  protected readonly interfaces = computed(
    () => this.state()?.network.interfaces ?? [],
  );
  protected readonly hasAssignmentChanges = computed(() =>
    !assignmentsEqual(this.state()?.assignments ?? {}, this.draftAssignments()),
  );

  public ngOnInit(): void {
    void this.refreshState();
    this.openStream();
  }

  public ngOnDestroy(): void {
    this.stream?.close();
    this.stream = null;
  }

  protected onRefresh(): void {
    void this.refreshState();
  }

  protected setActiveTab(tab: AppTab): void {
    this.activeTab.set(tab);
  }

  protected onShare(busid: string): void {
    this.runDeviceAction(busid, this.usbService.shareDevice(busid));
  }

  protected onUnshare(busid: string): void {
    this.runDeviceAction(busid, this.usbService.unshareDevice(busid));
  }

  protected onAssignmentChange(busid: string, clientId: string): void {
    const nextAssignments = { ...this.draftAssignments() };
    const trimmedClientID = clientId.trim();

    if (trimmedClientID.length === 0) {
      delete nextAssignments[busid];
    } else {
      nextAssignments[busid] = trimmedClientID;
    }

    this.draftAssignments.set(nextAssignments);
  }

  protected onApplyAssignments(): void {
    if (!this.hasAssignmentChanges()) {
      return;
    }

    this.error.set("");
    this.applyingAssignments.set(true);

    this.usbService
      .applyAssignments(this.draftAssignments())
      .pipe(
        finalize(() => {
          this.applyingAssignments.set(false);
        }),
      )
      .subscribe({
        next: (state: UsbAdminState) => {
          this.applyState(state);
        },
        error: (error: unknown) => {
          console.error(error);
          this.error.set(
            toRequestErrorMessage(
              error,
              "Не удалось применить назначения USB-устройств.",
            ),
          );
        },
      });
  }

  protected isBusy(busid: string): boolean {
    return this.busyBusIds()[busid] === true;
  }

  protected toDeviceLabel(device: UsbDeviceState): string {
    return device.description.trim().length > 0
      ? device.description
      : "USB устройство";
  }

  protected toUsbId(device: UsbDeviceState): string {
    const vendor = device.vendor_id || "----";
    const product = device.product_id || "----";
    return `${vendor}:${product}`;
  }

  protected selectedClientId(busid: string): string {
    return this.draftAssignments()[busid] ?? "";
  }

  protected assignedClient(device: UsbDeviceState): UsbClientState | null {
    const clientId = this.selectedClientId(device.busid);
    return this.clients().find((client) => client.clientId === clientId) ?? null;
  }

  protected clientLabel(client: UsbClientState): string {
    const primary = client.clientName.trim().length > 0 ? client.clientName : client.clientId;
    return client.online ? `${primary} (${client.hostname || client.clientId})` : `${primary} (offline)`;
  }

  protected readonly trackByBusId = (
    _index: number,
    item: UsbDeviceState,
  ): string => item.busid;
  protected readonly trackByClientId = (
    _index: number,
    item: UsbClientState,
  ): string => item.clientId;
  protected readonly trackByInterface = (
    _index: number,
    item: NetworkInterfaceState,
  ): string => item.device;
  protected readonly trackByAddress = (
    _index: number,
    item: NetworkAddress,
  ): string => item.cidr;
  protected readonly isUsbTab = computed(() => this.activeTab() === "usb");
  protected readonly isNetworkTab = computed(
    () => this.activeTab() === "network",
  );

  private openStream(): void {
    if (this.stream !== null) {
      return;
    }

    const stream = new EventSource("/api/usb/stream");

    stream.addEventListener("state", (event: MessageEvent<string>) => {
      try {
        this.applyState(JSON.parse(event.data) as UsbAdminState);
        this.connected.set(true);
        this.error.set("");
      } catch (error: unknown) {
        console.error(error);
      }
    });

    stream.addEventListener("error", (event: MessageEvent<string>) => {
      try {
        const payload = JSON.parse(event.data) as { error?: string };
        this.error.set(payload.error ?? "Не удалось обновить список USB.");
      } catch (error: unknown) {
        console.error(error);
      }
    });

    stream.onerror = () => {
      this.connected.set(false);
    };

    this.stream = stream;
  }

  private async refreshState(): Promise<void> {
    this.refreshing.set(true);
    await new Promise<void>((resolve: () => void) => {
      this.usbService.getState().subscribe({
        next: (state: UsbAdminState) => {
          this.applyState(state);
          this.connected.set(true);
          resolve();
        },
        error: (error: unknown) => {
          console.error(error);
          this.connected.set(false);
          this.error.set(
            toRequestErrorMessage(
              error,
              "Не удалось загрузить состояние USB-устройств.",
            ),
          );
          resolve();
        },
      });
    });
    this.refreshing.set(false);
  }

  private runDeviceAction(
    busid: string,
    request$: ReturnType<UsbService["shareDevice"]>,
  ): void {
    this.error.set("");
    this.busyBusIds.set({
      ...this.busyBusIds(),
      [busid]: true,
    });

    request$
      .pipe(
        finalize(() => {
          this.busyBusIds.set({
            ...this.busyBusIds(),
            [busid]: false,
          });
        }),
      )
      .subscribe({
        next: (state: UsbAdminState) => {
          this.applyState(state);
          this.connected.set(true);
        },
        error: (error: unknown) => {
          console.error(error);
          this.error.set(
            toRequestErrorMessage(
              error,
              "Операция с USB-устройством не выполнилась.",
            ),
          );
        },
      });
  }

  private applyState(state: UsbAdminState): void {
    this.state.set(state);
    if (!this.hasAssignmentChanges()) {
      this.draftAssignments.set({ ...state.assignments });
    }
  }
}

function assignmentsEqual(
  left: Record<string, string>,
  right: Record<string, string>,
): boolean {
  const leftEntries = Object.entries(left).sort(([leftKey], [rightKey]) =>
    leftKey.localeCompare(rightKey),
  );
  const rightEntries = Object.entries(right).sort(([leftKey], [rightKey]) =>
    leftKey.localeCompare(rightKey),
  );

  return JSON.stringify(leftEntries) === JSON.stringify(rightEntries);
}
