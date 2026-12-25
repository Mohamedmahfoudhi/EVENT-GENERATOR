import { describe, expect, it } from "vitest";
import { matchLocale } from "@/i18n/config";
import ar from "../../messages/ar.json";
import en from "../../messages/en.json";
import fr from "../../messages/fr.json";
import { safeNext } from "./safe-next";
import { organizationSchema } from "./schemas";

describe("safeNext", () => {
  it.each(["/organizations/1", "/invitations/accept?token=a"])("keeps %s", (path) => {
    expect(safeNext(path)).toBe(path);
  });
  it.each([null, "", "https://evil.example", "//evil.example", "/\\evil.example", "/\t/evil.example", "javascript:alert(1)"])(
    "refuses %j",
    (path) => {
      expect(safeNext(path)).toBe("/dashboard");
    },
  );
});

describe("matchLocale", () => {
  it.each([
    ["ar-TN,ar;q=0.9,fr;q=0.8", "ar"],
    ["de,en;q=0.5,fr;q=0.7", "fr"],
    ["de", "fr"],
    [null, "fr"],
  ])("%s gives %s", (header, locale) => {
    expect(matchLocale(header)).toBe(locale);
  });
});

describe("translations", () => {
  type Tree = { [key: string]: string | Tree };
  const flatten = (tree: Tree, prefix = ""): [string, string][] =>
    Object.entries(tree).flatMap(([key, value]) =>
      typeof value === "string" ? [[prefix + key, value] as [string, string]] : flatten(value, `${prefix}${key}.`),
    );
  // Languages have different plural forms, so a placeholder may appear more than once.
  const placeholders = (text: string) => [...new Set(text.match(/\{\w+\}/g))].sort();
  const source = flatten(en);
  it.each([["fr", fr], ["ar", ar]])("%s has the same keys and placeholders as en", (_, messages) => {
    const target = new Map(flatten(messages));
    expect([...target.keys()].sort()).toEqual(source.map(([key]) => key).sort());
    for (const [key, text] of source) expect([key, placeholders(target.get(key)!)]).toEqual([key, placeholders(text)]);
  });
});

describe("organizationSchema", () => {
  const valid = {
    name: "ATIC", type: "association", description: "", email: "", phone: "", website: "",
    address_line: "", city: "", postal_code: "", country: "TN",
  };
  it("accepts empty optional fields", () => {
    expect(organizationSchema.safeParse(valid).success).toBe(true);
  });
  it.each([["email", "x", "email"], ["phone", "call me", "phone"], ["website", "javascript:alert(1)", "http_url"], ["name", " ", "required"]])(
    "refuses %s = %j",
    (field, value, code) => {
      const result = organizationSchema.safeParse({ ...valid, [field]: value });
      expect(result.error?.issues[0]).toMatchObject({ path: [field], message: code });
    },
  );
});
