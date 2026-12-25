import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import type { PageConfig } from "@/lib/types";
import { defaultPage } from "@/test/page";
import { renderApp } from "@/test/render";
import { applyTemplate, changeSection, contrastProblems, moveSection } from "./design";
import { DesignControls } from "./design-controls";

const types = (config: PageConfig) => config.sections.map((s) => s.type);

describe("design", () => {
  it("keeps the header first and the footer last", () => {
    expect(types(moveSection(defaultPage, 2, 3)).slice(0, 4)).toEqual(["header", "hero", "agenda", "description"]);
    const last = defaultPage.sections.length - 1;
    for (const [from, to] of [[1, 0], [last - 1, last], [0, 1], [last, 1]]) {
      expect(moveSection(defaultPage, from, to)).toBe(defaultPage);
    }
  });

  it("changes the look without losing what was written", () => {
    const written = changeSection(defaultPage, "agenda", { title: { fr: "Déroulé" }, variant: "compact" });
    const template = { ...moveSection(defaultPage, 3, 2), layout: "stacked" as const };
    const result = applyTemplate(written, template);
    expect(types(result)).toEqual(types(template));
    expect(result.layout).toBe("stacked");
    expect(result.sections[2]).toMatchObject({ type: "agenda", variant: "timeline", title: { fr: "Déroulé" } });
  });

  it("finds colors that are hard to read", () => {
    expect(contrastProblems(defaultPage.theme)).toEqual([]);
    expect(contrastProblems({ ...defaultPage.theme, text: "#999999", primary: "#ffee00" })).toEqual(["text", "primary"]);
  });
});

describe("DesignControls", () => {
  it("hides, moves and renames sections", async () => {
    const changed = vi.fn();
    function Editor() {
      const [value, setValue] = useState(defaultPage);
      return (
        <DesignControls
          value={value}
          locales={["fr", "ar"]}
          onChange={(v) => {
            changed(v);
            setValue(v);
          }}
        />
      );
    }
    renderApp(<Editor />);
    const latest = (): PageConfig => changed.mock.lastCall![0];
    await userEvent.click(screen.getByRole("checkbox", { name: "Sponsors" }));
    expect(latest().sections.find((s) => s.type === "sponsors")!.visible).toBe(false);
    expect(screen.getByRole("button", { name: "Move Opening up" })).toBeDisabled();
    expect(screen.queryByRole("button", { name: "Move Header down" })).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Move Programme up" }));
    expect(types(latest())[2]).toBe("agenda");
    await userEvent.click(screen.getByText("Customize Programme"));
    await userEvent.type(screen.getAllByLabelText("Title (Français)")[3], "D");
    expect(latest().sections.some((s) => s.title.fr === "D")).toBe(true);
  });
});
