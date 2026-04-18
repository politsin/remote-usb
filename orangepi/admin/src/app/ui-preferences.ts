const PREVIEW_ROTATION_KEY = "webcam.previewRotation";
const DEFAULT_PREVIEW_ROTATION = 90;

export function loadPreviewRotation(): number {
  if (typeof window === "undefined") {
    return DEFAULT_PREVIEW_ROTATION;
  }

  const rawValue = window.localStorage.getItem(PREVIEW_ROTATION_KEY);
  const parsed = Number(rawValue);

  if (!Number.isFinite(parsed)) {
    return DEFAULT_PREVIEW_ROTATION;
  }

  return normalizeRotation(parsed);
}

export function savePreviewRotation(value: number): void {
  if (typeof window === "undefined") {
    return;
  }

  window.localStorage.setItem(
    PREVIEW_ROTATION_KEY,
    String(normalizeRotation(value)),
  );
}

function normalizeRotation(value: number): number {
  const normalized = (((Math.round(value / 90) * 90) % 360) + 360) % 360;

  return normalized;
}
