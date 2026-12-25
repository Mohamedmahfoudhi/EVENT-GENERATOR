import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

export const router = { push: vi.fn(), replace: vi.fn(), refresh: vi.fn() };
// Fonts are resolved by the build of Next.js.
const font = () => ({ variable: "" });
vi.mock("next/font/google", () => ({ Amiri: font, Cairo: font }));
vi.mock("next/navigation", () => ({
  useRouter: () => router,
  usePathname: () => "/",
  useSearchParams: () => new URLSearchParams(),
  notFound: () => {
    throw new Error("not found");
  },
  useParams: () => ({ orgId: "org-1", eventId: "e1" }),
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});
