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
const viewerRoot = fileURLToPath(new URL(".", import.meta.url));
const backend = process.env.ARIS_STUDY_API || "http://127.0.0.1:8080";

export default defineConfig({
  plugins: [repoFileServer(repositoryRoot)],
  server: {
    host: "127.0.0.1",
    fs: {
      strict: true,
      allow: [viewerRoot, path.join(repositoryRoot, "course-graphs")],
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

function repoFileServer(root: string): Plugin {
  return {
    name: "aris-study-repo-file-server",
    configureServer(server) {
      server.middlewares.use(fileMiddleware(root));
    },
    configurePreviewServer(server) {
      server.middlewares.use(fileMiddleware(root));
    },
  };
}

function fileMiddleware(root: string): Connect.NextHandleFunction {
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

    handleFileRequest(root, url, res).catch((error: unknown) => {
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

async function handleFileRequest(root: string, url: URL, res: http.ServerResponse): Promise<void> {
  const rootReal = await fs.realpath(root);
  if (url.pathname === "/files") {
    const files = await listFiles(root, rootReal);
    writeJSON(res, 200, { root: path.basename(root), files });
    return;
  }

  const relativePath = decodeURIComponent(url.pathname.slice("/files/".length));
  const absolutePath = await resolveGraphFile(root, rootReal, relativePath);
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

async function listFiles(root: string, rootReal: string): Promise<FileEntry[]> {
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
      const absolutePath = path.join(root, relativePath);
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
      const safePath = await resolveGraphFile(root, rootReal, relativePath);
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
    await walk(path.join(root, graphRoot), graphRoot);
  }
  return files;
}

export async function resolveGraphFile(root: string, rootReal: string, relativePath: string): Promise<string> {
  const graphRoot = allowedGraphFileRoot(relativePath);
  if (!graphRoot) {
    throw new FileServerError(403, "file is not an allowed graph asset");
  }
  const realPath = await safeResolve(root, rootReal, relativePath);
  const allowedRootReal = await fs.realpath(path.join(root, graphRoot));
  if (realPath !== allowedRootReal && !realPath.startsWith(`${allowedRootReal}${path.sep}`)) {
    throw new FileServerError(403, "path escapes graph asset root");
  }
  return realPath;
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
