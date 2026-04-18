import { HttpClient } from "@angular/common/http";
import { Injectable, inject } from "@angular/core";
import { Observable } from "rxjs";
import { UsbAdminState } from "./usb.models";

@Injectable({
  providedIn: "root",
})
export class UsbService {
  private readonly http = inject(HttpClient);

  public getState(): Observable<UsbAdminState> {
    return this.http.get<UsbAdminState>("/api/usb/state");
  }

  public shareDevice(busid: string): Observable<UsbAdminState> {
    return this.http.post<UsbAdminState>(`/api/usb/devices/${busid}/share`, {});
  }

  public unshareDevice(busid: string): Observable<UsbAdminState> {
    return this.http.post<UsbAdminState>(
      `/api/usb/devices/${busid}/unshare`,
      {},
    );
  }

  public applyAssignments(assignments: Record<string, string>): Observable<UsbAdminState> {
    return this.http.put<UsbAdminState>("/api/usb/assignments", {
      assignments,
    });
  }
}
