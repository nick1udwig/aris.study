const graphFileRoots = new Set(["course-graphs", "historical-course-graphs"]);

export function allowedGraphFileRoot(relativePath: string): string | null {
  if (relativePath.includes("\\")) {
    return null;
  }
  const parts = relativePath.split("/");
  if (
    parts.length < 2
    || !graphFileRoots.has(parts[0])
    || parts.some((part) => part === "" || part === "." || part === ".." || part.startsWith("."))
    || !parts.at(-1)?.toLowerCase().endsWith(".json")
  ) {
    return null;
  }
  return parts[0];
}

export function allowedGraphFileRoots(): string[] {
  return [...graphFileRoots];
}
