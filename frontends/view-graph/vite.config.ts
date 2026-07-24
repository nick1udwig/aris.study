import { createReadStream } from "node:fs";
import fs from "node:fs/promises";
import http from "node:http";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig, type Connect, type Plugin } from "vite";

import { allowedGraphFileRoot, allowedGraphFileRoots } from "./src/serverFiles.ts";

interface FileEntry {
  path: string;
  name: string;
  size: number;
  mtimeMs: number;
}

const repositoryRoot = fileURLToPath(new URL("../..", import.meta.url));
const courseRepositoryRoot = path.resolve(repositoryRoot, "../courses");
const viewerRoot = fileURLToPath(new URL(".", import.meta.url));
const backend = process.env.ARIS_STUDY_API || "http://127.0.0.1:8080";
const graphFileRoots: Readonly<Record<string, string>> = {
  "course-graphs": path.join(courseRepositoryRoot, "course-graphs"),
  "historical-course-graphs": path.join(courseRepositoryRoot, "historical-course-graphs"),
};

export default defineConfig({
  plugins: [repoFileServer(graphFileRoots)],
  server: {
    host: "127.0.0.1",
    fs: {
      strict: true,
      allow: [viewerRoot, ...Object.values(graphFileRoots)],
    },
    proxy: {
      "/courses": backend,
    },
  },
  preview: {
    host: "127.0.0.1",
    proxy: {
      "/courses": backend,
    },
  },
});

function repoFileServer(roots: Readonly<Record<string, string>>): Plugin {
  return {
    name: "aris-study-repo-file-server",
    configureServer(server) {
      server.middlewares.use(fileMiddleware(roots));
    },
    configurePreviewServer(server) {
      server.middlewares.use(fileMiddleware(roots));
    },
  };
}

function fileMiddleware(roots: Readonly<Record<string, string>>): Connect.NextHandleFunction {
  return (req, res, next) => {
    if (!req.url) {
      next();
      return;
    }
    const url = new URL(req.url, "http://localhost");
    if (url.pathname !== "/files" && !url.pathname.startsWith("/files/")) {
      next();
      return;
    }

    handleFileRequest(roots, url, res).catch((error: unknown) => {
      if (error instanceof FileServerError) {
        writeJSON(res, error.status, { error: error.message });
        return;
      }
      const message = error instanceof Error ? error.message : "file server error";
      writeJSON(res, 500, { error: message });
    });
  };
}

class FileServerError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function handleFileRequest(
  roots: Readonly<Record<string, string>>,
  url: URL,
  res: http.ServerResponse,
): Promise<void> {
  if (url.pathname === "/files") {
    const files = await listFiles(roots);
    writeJSON(res, 200, { root: "course content", files });
    return;
  }

  const relativePath = decodeURIComponent(url.pathname.slice("/files/".length));
  const absolutePath = await resolveGraphFile(roots, relativePath);
  const stat = await fs.stat(absolutePath);
  if (!stat.isFile()) {
    writeJSON(res, 404, { error: "not a file" });
    return;
  }

  res.statusCode = 200;
  res.setHeader("Content-Type", contentType(absolutePath));
  res.setHeader("Content-Length", String(stat.size));
  createReadStream(absolutePath).pipe(res);
}

async function listFiles(roots: Readonly<Record<string, string>>): Promise<FileEntry[]> {
  const files: FileEntry[] = [];

  async function walk(directory: string, relativeDir: string): Promise<void> {
    const entries = await fs.readdir(directory, { withFileTypes: true });
    entries.sort((left, right) => {
      if (left.isDirectory() !== right.isDirectory()) {
        return left.isDirectory() ? -1 : 1;
      }
      return left.name.localeCompare(right.name);
    });

    for (const entry of entries) {
      if (entry.isSymbolicLink()) {
        continue;
      }
      const relativePath = relativeDir ? `${relativeDir}/${entry.name}` : entry.name;
      const absolutePath = path.join(directory, entry.name);
      if (entry.isDirectory()) {
        if (!entry.name.startsWith(".")) {
          await walk(absolutePath, relativePath);
        }
        continue;
      }
      if (!entry.isFile()) {
        continue;
      }
      if (!allowedGraphFileRoot(relativePath)) {
        continue;
      }
      const safePath = await resolveGraphFile(roots, relativePath);
      const stat = await fs.stat(safePath);
      files.push({
        path: relativePath,
        name: entry.name,
        size: stat.size,
        mtimeMs: stat.mtimeMs,
      });
    }
  }

  for (const graphRoot of allowedGraphFileRoots()) {
    const physicalRoot = roots[graphRoot];
    if (!physicalRoot) {
      throw new Error(`missing physical path for graph root ${graphRoot}`);
    }
    await walk(physicalRoot, graphRoot);
  }
  return files;
}

export async function resolveGraphFile(
  roots: Readonly<Record<string, string>>,
  relativePath: string,
): Promise<string> {
  const graphRoot = allowedGraphFileRoot(relativePath);
  if (!graphRoot) {
    throw new FileServerError(403, "file is not an allowed graph asset");
  }
  const physicalRoot = roots[graphRoot];
  if (!physicalRoot) {
    throw new FileServerError(403, "file root is not configured");
  }
  const rootReal = await fs.realpath(physicalRoot);
  return safeResolve(
    physicalRoot,
    rootReal,
    relativePath.slice(graphRoot.length + 1),
  );
}

async function safeResolve(root: string, rootReal: string, relativePath: string): Promise<string> {
  if (path.isAbsolute(relativePath)) {
    throw new FileServerError(403, "absolute paths are not allowed");
  }
  const rootResolved = path.resolve(root);
  const absolutePath = path.resolve(root, relativePath);
  if (absolutePath !== rootResolved && !absolutePath.startsWith(`${rootResolved}${path.sep}`)) {
    throw new FileServerError(403, "path escapes file root");
  }
  let realPath: string;
  try {
    realPath = await fs.realpath(absolutePath);
  } catch {
    throw new FileServerError(404, "file not found");
  }
  if (realPath !== rootReal && !realPath.startsWith(`${rootReal}${path.sep}`)) {
    throw new FileServerError(403, "path escapes file root");
  }
  return realPath;
}

function writeJSON(res: http.ServerResponse, status: number, body: unknown): void {
  const data = JSON.stringify(body);
  res.statusCode = status;
  res.setHeader("Content-Type", "application/json; charset=utf-8");
  res.setHeader("Content-Length", Buffer.byteLength(data));
  res.end(data);
}

function contentType(filePath: string): string {
  switch (path.extname(filePath).toLowerCase()) {
    case ".json":
      return "application/json; charset=utf-8";
    case ".txt":
    case ".md":
    case ".ts":
    case ".js":
    case ".css":
    case ".html":
      return "text/plain; charset=utf-8";
    default:
      return "application/octet-stream";
  }
}
