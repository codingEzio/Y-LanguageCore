/** Fold spacing, letter case and Latin accents while preserving script marks. */
export function normalizeSearchTerm(
  value: string,
  preserveEnye = true,
): string {
  return value.normalize("NFKC").toLowerCase().normalize("NFD")
    .replace(
      /(\p{Script=Latin})(\p{Mark}+)/gu,
      (_, base: string, marks: string) =>
        preserveEnye && base === "n" && marks.includes("\u0303") ? "ñ" : base,
    )
    .normalize("NFC").replace(/\s+/gu, " ").trim();
}
