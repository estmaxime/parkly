#!/usr/bin/env node

const fs = require("fs");
const path = require("path");
const YAML = require("yaml");

const ROOT_DIR = path.resolve(__dirname, "..");
const COLLECTIONS_DIR = path.join(ROOT_DIR, "collections");
const GLOBALS_FILE = path.join(ROOT_DIR, "globals", "workspace.globals.yaml");
const DIST_DIR = path.join(ROOT_DIR, "dist");
const MAX_SORT_ORDER = Number.MAX_SAFE_INTEGER;

main();

function main() {
  const options = parseArgs(process.argv.slice(2));
  const selectedCollection = resolveCollectionName(options.collection);
  const selectedCollectionDir = path.join(COLLECTIONS_DIR, selectedCollection);

  const collectionDefinition =
    readYamlIfExists(
      path.join(selectedCollectionDir, ".resources", "definition.yaml"),
    ) || {};

  const collection = buildCollection(
    selectedCollectionDir,
    collectionDefinition,
  );
  const globals = buildGlobals(readYamlIfExists(GLOBALS_FILE));

  fs.mkdirSync(DIST_DIR, { recursive: true });

  const collectionOut = path.join(
    DIST_DIR,
    "collection.postman_collection.json",
  );
  const globalsOut = path.join(DIST_DIR, "globals.postman_globals.json");

  fs.writeFileSync(
    collectionOut,
    `${JSON.stringify(collection, null, 2)}\n`,
    "utf8",
  );
  fs.writeFileSync(globalsOut, `${JSON.stringify(globals, null, 2)}\n`, "utf8");

  console.log(
    `Collection: ${toRelative(collectionOut)} (source: ${selectedCollection})`,
  );
  console.log(`Globals:    ${toRelative(globalsOut)}`);
}

function parseArgs(args) {
  const options = {};

  for (let i = 0; i < args.length; i += 1) {
    const arg = args[i];
    if (arg === "--collection") {
      const value = args[i + 1];
      if (!value) {
        throw new Error("Missing value for --collection.");
      }
      options.collection = value;
      i += 1;
      continue;
    }
    throw new Error(`Unsupported argument: ${arg}`);
  }

  return options;
}

function resolveCollectionName(collectionName) {
  const collectionNames = fs
    .readdirSync(COLLECTIONS_DIR, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => entry.name)
    .sort((a, b) => a.localeCompare(b));

  if (collectionNames.length === 0) {
    throw new Error(`No collection directories found in ${COLLECTIONS_DIR}`);
  }

  if (collectionName) {
    if (!collectionNames.includes(collectionName)) {
      throw new Error(
        `Unknown collection "${collectionName}". Available: ${collectionNames.join(", ")}`,
      );
    }
    return collectionName;
  }

  return collectionNames[0];
}

function buildCollection(collectionDir, definition) {
  const { items } = buildFolderItems(collectionDir);

  const info = {
    name: definition.name || path.basename(collectionDir),
    schema:
      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
  };

  if (definition.description) {
    info.description = definition.description;
  }

  const collection = {
    info,
    item: items,
  };

  const variables = objectToVariableList(definition.variables);
  if (variables.length > 0) {
    collection.variable = variables;
  }

  return collection;
}

function buildFolderItems(folderDir) {
  const entries = fs.readdirSync(folderDir, { withFileTypes: true });
  const collected = [];

  for (const entry of entries) {
    if (entry.name === ".resources") {
      continue;
    }

    const fullPath = path.join(folderDir, entry.name);

    if (entry.isFile() && entry.name.endsWith(".request.yaml")) {
      const requestSpec = readYaml(fullPath);
      if (requestSpec.$kind && requestSpec.$kind !== "http-request") {
        continue;
      }
      const requestItem = buildRequestItem(requestSpec, fullPath);
      collected.push({
        kind: "request",
        sortOrder: parseSortOrder(requestSpec.order),
        name: requestItem.name,
        item: requestItem,
      });
      continue;
    }

    if (entry.isDirectory()) {
      const folderResult = buildFolderNode(fullPath);
      if (folderResult) {
        collected.push({
          kind: "folder",
          sortOrder: folderResult.sortOrder,
          name: folderResult.item.name,
          item: folderResult.item,
        });
      }
    }
  }

  collected.sort((a, b) => compareItems(a, b));

  return {
    items: collected.map((entry) => entry.item),
    minSortOrder:
      collected.length > 0
        ? Math.min(...collected.map((entry) => entry.sortOrder))
        : MAX_SORT_ORDER,
  };
}

function buildFolderNode(folderDir) {
  const definition =
    readYamlIfExists(path.join(folderDir, ".resources", "definition.yaml")) ||
    {};

  const folderName = definition.name || path.basename(folderDir);
  const { items, minSortOrder } = buildFolderItems(folderDir);

  if (items.length === 0) {
    return null;
  }

  const folderItem = {
    name: folderName,
    item: items,
  };

  if (definition.description) {
    folderItem.description = definition.description;
  }

  return {
    item: folderItem,
    sortOrder: minSortOrder,
  };
}

function buildRequestItem(requestSpec, sourceFile) {
  const request = {
    method: requestSpec.method || "GET",
    url: buildUrl(requestSpec.url, requestSpec.queryParams),
  };

  const headers = normalizeHeaders(requestSpec.headers);
  if (headers.length > 0) {
    request.header = headers;
  }

  if (requestSpec.description) {
    request.description = requestSpec.description;
  }

  if (requestSpec.body) {
    request.body = buildBody(requestSpec.body, sourceFile);
  }

  const item = {
    name: requestSpec.name || path.basename(sourceFile, ".request.yaml"),
    request,
  };

  const events = buildEvents(requestSpec.scripts);
  if (events.length > 0) {
    item.event = events;
  }

  return item;
}

function buildUrl(rawUrl, queryParams) {
  const safeRawUrl = String(rawUrl || "");
  const queryEntries = normalizeQueryParams(queryParams);

  if (queryEntries.length === 0) {
    return safeRawUrl;
  }

  const queryString = queryEntries
    .map((entry) => `${entry.key}=${entry.value}`)
    .join("&");
  const separator = safeRawUrl.includes("?") ? "&" : "?";

  return `${safeRawUrl}${separator}${queryString}`;
}

function normalizeQueryParams(queryParams) {
  if (
    !queryParams ||
    typeof queryParams !== "object" ||
    Array.isArray(queryParams)
  ) {
    return [];
  }

  return Object.entries(queryParams).map(([key, value]) => ({
    key,
    value: value == null ? "" : String(value),
  }));
}

function normalizeHeaders(headers) {
  if (!Array.isArray(headers)) {
    return [];
  }

  return headers
    .filter((header) => header && header.key)
    .map((header) => ({
      key: String(header.key),
      value: header.value == null ? "" : String(header.value),
    }));
}

function buildBody(bodySpec, sourceFile) {
  const bodyType = bodySpec.type;

  if (bodyType === "json") {
    return {
      mode: "raw",
      raw: bodySpec.content == null ? "" : String(bodySpec.content),
      options: {
        raw: {
          language: "json",
        },
      },
    };
  }

  if (bodyType === "formdata") {
    const entries = Array.isArray(bodySpec.content) ? bodySpec.content : [];
    return {
      mode: "formdata",
      formdata: entries.map((entry) => normalizeFormDataEntry(entry)),
    };
  }

  throw new Error(
    `Unsupported body type "${bodyType}" in ${toRelative(sourceFile)}`,
  );
}

function normalizeFormDataEntry(entry) {
  const normalizedType = entry && entry.type === "file" ? "file" : "text";
  const normalized = {
    key: entry && entry.key ? String(entry.key) : "",
    type: normalizedType,
  };

  if (normalizedType === "file") {
    const fileSrc = normalizeFileSource(entry && entry.src);
    if (fileSrc) {
      normalized.src = fileSrc;
    } else {
      normalized.disabled = true;
    }
    const contentType =
      entry && entry.contentType != null ? String(entry.contentType).trim() : "";
    if (contentType) {
      normalized.contentType = contentType;
    }
    return normalized;
  }

  normalized.value = entry && entry.value != null ? String(entry.value) : "";
  return normalized;
}

function normalizeFileSource(src) {
  if (Array.isArray(src)) {
    for (const candidate of src) {
      if (candidate == null) {
        continue;
      }
      const normalized = String(candidate).trim();
      if (normalized.length > 0) {
        return normalized;
      }
    }
    return "";
  }

  if (src == null) {
    return "";
  }

  return String(src).trim();
}

function buildEvents(scripts) {
  if (!Array.isArray(scripts)) {
    return [];
  }

  return scripts
    .map((scriptSpec) => normalizeEventScript(scriptSpec))
    .filter((event) => event !== null);
}

function normalizeEventScript(scriptSpec) {
  if (!scriptSpec || !scriptSpec.code) {
    return null;
  }

  let listen = null;
  if (scriptSpec.type === "afterResponse") {
    listen = "test";
  } else if (scriptSpec.type === "beforeRequest") {
    listen = "prerequest";
  }

  if (!listen) {
    return null;
  }

  return {
    listen,
    script: {
      type: scriptSpec.language || "text/javascript",
      exec: String(scriptSpec.code).replace(/\r\n/g, "\n").split("\n"),
    },
  };
}

function buildGlobals(globalsDefinition) {
  const defaults = {
    name: "Globals",
    values: [],
  };

  const source = globalsDefinition || defaults;
  const values = Array.isArray(source.values) ? source.values : [];

  return {
    name: source.name || defaults.name,
    values: values
      .filter((value) => value && value.key)
      .map((value) => ({
        key: String(value.key),
        value: value.value == null ? "" : String(value.value),
        enabled: value.enabled !== false,
      })),
    _postman_variable_scope: "globals",
    _postman_exported_at: new Date().toISOString(),
    _postman_exported_using: "parkly-newman-assets",
  };
}

function objectToVariableList(valueMap) {
  if (!valueMap || typeof valueMap !== "object" || Array.isArray(valueMap)) {
    return [];
  }

  return Object.entries(valueMap).map(([key, value]) => ({
    key,
    value: value == null ? "" : String(value),
  }));
}

function parseSortOrder(value) {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : MAX_SORT_ORDER;
}

function compareItems(a, b) {
  if (a.sortOrder !== b.sortOrder) {
    return a.sortOrder - b.sortOrder;
  }

  if (a.kind !== b.kind) {
    if (a.kind === "folder") {
      return -1;
    }
    if (b.kind === "folder") {
      return 1;
    }
  }

  return a.name.localeCompare(b.name);
}

function readYaml(filePath) {
  const raw = fs.readFileSync(filePath, "utf8");
  return YAML.parse(raw);
}

function readYamlIfExists(filePath) {
  if (!fs.existsSync(filePath)) {
    return null;
  }
  return readYaml(filePath);
}

function toRelative(filePath) {
  return path.relative(ROOT_DIR, filePath) || ".";
}
