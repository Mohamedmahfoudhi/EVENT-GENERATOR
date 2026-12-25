export async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}

/** Opens the share sheet of the device. Returns false when there is none, so the caller can copy instead. */
export async function nativeShare(title: string, url: string) {
  if (!navigator.share) return false;
  try {
    await navigator.share({ title, url });
  } catch (error) {
    // Closing the sheet is a choice, not a failure.
    return error instanceof DOMException && error.name === "AbortError";
  }
  return true;
}
