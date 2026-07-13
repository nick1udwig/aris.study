export interface ViewerNavigation {
  courseID: string;
  returnURL: string;
}

export function viewerNavigation(search: string): ViewerNavigation {
  const params = new URLSearchParams(search);
  return {
    courseID: params.get("course")?.trim() || "",
    returnURL: safeReturnURL(params.get("return") || ""),
  };
}

export function courseAPIURL(courseID: string, currentURL: string): string {
  return new URL(`/courses/${encodeURIComponent(courseID)}`, currentURL).toString();
}

function safeReturnURL(value: string): string {
  if (!value) {
    return "";
  }
  try {
    const url = new URL(value);
    return url.protocol === "http:" || url.protocol === "https:" ? url.toString() : "";
  } catch {
    return "";
  }
}
