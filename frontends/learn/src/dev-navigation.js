export function requestedCourseID(search) {
  return new URLSearchParams(search).get("course")?.trim() || "";
}

export function learnerCourseURL(currentURL, learnerID, courseID) {
  const url = new URL(currentURL);
  // Learner identity comes exclusively from the authenticated session.
  url.searchParams.delete("learner");
  if (courseID) {
    url.searchParams.set("course", courseID);
  } else {
    url.searchParams.delete("course");
  }
  url.hash = "";
  return url.toString();
}

export function graphViewerCourseURL(viewerURL, currentURL, learnerID, courseID) {
  if (!viewerURL || !courseID) {
    return "";
  }
  const learnerURL = new URL(currentURL);
  const url = new URL(viewerURL, learnerURL);
  if (isLoopback(url.hostname) && !isLoopback(learnerURL.hostname)) {
    url.hostname = learnerURL.hostname;
  }
  url.searchParams.set("course", courseID);
  url.searchParams.set("return", learnerCourseURL(currentURL, learnerID, courseID));
  return url.toString();
}

function isLoopback(hostname) {
  return hostname === "127.0.0.1" || hostname === "localhost" || hostname === "[::1]";
}
