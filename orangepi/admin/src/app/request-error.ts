export function toRequestErrorMessage(
  error: unknown,
  fallback: string,
): string {
  if (typeof error !== "object" || error === null) {
    return fallback;
  }

  const { error: payload } = error as {
    error?: { error?: string } | string;
  };

  if (typeof payload === "string" && payload.trim().length > 0) {
    return payload.trim();
  }

  if (
    typeof payload === "object" &&
    payload !== null &&
    typeof payload.error === "string" &&
    payload.error.trim().length > 0
  ) {
    return payload.error.trim();
  }

  return fallback;
}
