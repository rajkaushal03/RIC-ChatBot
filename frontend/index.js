const API_BASE = "/api/v1";
const elements = {
  sidebar: document.querySelector("#sidebar"),
  navItems: [...document.querySelectorAll(".nav-item")],
  views: [...document.querySelectorAll(".view")],
  topbarTitle: document.querySelector("#topbar-title"),
  chatForm: document.querySelector("#chat-form"),
  chatInput: document.querySelector("#chat-input"),
  sendButton: document.querySelector("#send-button"),
  conversation: document.querySelector("#conversation"),
  welcome: document.querySelector("#welcome-content"),
  messageList: document.querySelector("#message-list"),
  documentCount: document.querySelector("#document-count"),
  documentList: document.querySelector("#document-list"),
  documentsSubtitle: document.querySelector("#documents-subtitle"),
  documentsTotal: document.querySelector("#documents-total"),
  documentFile: document.querySelector("#document-file"),
  fileDrop: document.querySelector("#file-drop"),
  fileLabel: document.querySelector("#file-label"),
  uploadButton: document.querySelector("#upload-button"),
  uploadFeedback: document.querySelector("#upload-feedback"),
  reindexButton: document.querySelector("#reindex-button"),
  reindexResult: document.querySelector("#reindex-result"),
  sidebarStatusDot: document.querySelector("#sidebar-status-dot"),
  sidebarStatusLabel: document.querySelector("#sidebar-status-label"),
  sidebarModel: document.querySelector("#sidebar-model"),
  playgroundModel: document.querySelector("#playground-model"),
  modelList: document.querySelector("#model-list"),
  ollamaVersion: document.querySelector("#ollama-version"),
  playgroundTabs: [...document.querySelectorAll(".playground-tab")],
  playgroundForm: document.querySelector("#playground-form"),
  playgroundInput: document.querySelector("#playground-input"),
  playgroundInputLabel: document.querySelector("#playground-input-label"),
  playgroundSubmit: document.querySelector("#playground-submit"),
  playgroundRoute: document.querySelector("#playground-route"),
  playgroundResponse: document.querySelector("#playground-response code"),
  aboutDialog: document.querySelector("#about-dialog"),
  aboutApiStatus: document.querySelector("#about-api-status"),
  aboutChatModel: document.querySelector("#about-chat-model"),
  aboutEmbeddingModel: document.querySelector("#about-embedding-model"),
};

const state = {
  systemInfo: null,
  activeTool: "chat",
  isSendingMessage: false,
};

function apiUrl(path) {
  return `${API_BASE}${path}`;
}

async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  headers.set("Accept", "application/json");
  if (options.body && !(options.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }

  let response;
  try {
    response = await fetch(apiUrl(path), {
      ...options,
      headers,
    });
  } catch (error) {
    throw new Error(`Could not reach the API at ${apiUrl(path)}. Check that the backend is running.`);
  }

  const responseText = await response.text();
  let data = null;
  if (responseText) {
    try {
      data = JSON.parse(responseText);
    } catch {
      data = responseText;
    }
  }

  if (!response.ok) {
    const message = data && typeof data === "object"
      ? data.message || data.error || `Request failed (${response.status})`
      : `Request failed (${response.status})`;
    throw new Error(message);
  }
  return data;
}

function showToast(message, type = "success") {
  const toast = document.createElement("div");
  toast.className = `toast${type === "error" ? " error" : ""}`;
  toast.textContent = message;
  document.querySelector("#toast-region").append(toast);
  window.setTimeout(() => toast.remove(), 4200);
}

function setView(viewId) {
  const titles = {
    "chat-view": "Ask a question",
    "documents-view": "Knowledge base",
    "ollama-view": "Model playground",
  };
  for (const view of elements.views) {
    const active = view.id === viewId;
    view.hidden = !active;
    view.classList.toggle("active", active);
  }
  for (const item of elements.navItems) {
    item.classList.toggle("active", item.dataset.view === viewId);
  }
  elements.topbarTitle.textContent = titles[viewId] || "Workspace";
  elements.sidebar.classList.remove("is-open");
  document.querySelector("#mobile-menu-button").setAttribute("aria-expanded", "false");

  if (viewId === "documents-view") loadDocuments();
  if (viewId === "ollama-view") loadOllamaInfo();
}

function addMessage(role, text, meta = "", isError = false) {
  const row = document.createElement("article");
  row.className = `message-row ${role}${isError ? " message-error" : ""}`;

  const avatar = document.createElement("div");
  avatar.className = "message-avatar";
  avatar.setAttribute("aria-hidden", "true");
  avatar.textContent = role === "user" ? "Y" : "R";

  const content = document.createElement("div");
  content.className = "message-content";
  const bubble = document.createElement("div");
  bubble.className = "message-bubble";
  if (role === "assistant" && !isError) {
    renderAssistantMessage(bubble, text);
  } else {
    bubble.textContent = text;
  }
  content.append(bubble);
  if (meta) {
    const metadata = document.createElement("div");
    metadata.className = "message-meta";
    metadata.textContent = meta;
    content.append(metadata);
  }

  row.append(avatar, content);
  elements.messageList.append(row);
  elements.welcome.hidden = true;
  elements.conversation.scrollTop = elements.conversation.scrollHeight;
  return row;
}

function renderAssistantMessage(container, text) {
  const codeBlockPattern = /```([^\n`]*)\n([\s\S]*?)```/g;
  let lastIndex = 0;
  let match;
  let hasCodeBlock = false;

  while ((match = codeBlockPattern.exec(text)) !== null) {
    hasCodeBlock = true;
    container.append(document.createTextNode(text.slice(lastIndex, match.index)));

    const language = match[1].trim().toLowerCase();
    const code = match[2].replace(/\n$/, "");
    const block = document.createElement("div");
    block.className = "terminal-block";

    const toolbar = document.createElement("div");
    toolbar.className = "terminal-toolbar";
    const label = document.createElement("span");
    label.className = "terminal-label";
    label.textContent = ["bash", "sh", "shell"].includes(language)
      ? "BASH"
      : (language || "CODE").toUpperCase();

    const copyButton = document.createElement("button");
    copyButton.className = "terminal-copy-button";
    copyButton.type = "button";
    copyButton.textContent = "Copy";
    copyButton.setAttribute("aria-label", "Copy code to clipboard");
    copyButton.addEventListener("click", async () => {
      if (await copyTextToClipboard(code)) {
        copyButton.textContent = "Copied";
        window.setTimeout(() => {
          copyButton.textContent = "Copy";
        }, 1600);
      } else {
        showToast("Could not copy code to clipboard.", "error");
      }
    });

    const pre = document.createElement("pre");
    pre.className = "terminal-code";
    const codeElement = document.createElement("code");
    codeElement.textContent = code;
    pre.append(codeElement);
    toolbar.append(label, copyButton);
    block.append(toolbar, pre);
    container.append(block);
    lastIndex = codeBlockPattern.lastIndex;
  }

  container.append(document.createTextNode(text.slice(lastIndex)));
  if (hasCodeBlock) container.classList.add("has-code");
}

async function copyTextToClipboard(text) {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall back for browsers that restrict clipboard access on non-HTTPS pages.
    }
  }

  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.append(textarea);
  textarea.select();
  try {
    return document.execCommand("copy");
  } catch {
    return false;
  } finally {
    textarea.remove();
  }
}

function addTypingIndicator() {
  const row = document.createElement("article");
  row.className = "message-row assistant";
  row.innerHTML = '<div class="message-avatar" aria-hidden="true">R</div><div class="message-bubble"><div class="typing-indicator" aria-label="Assistant is responding"><span></span><span></span><span></span></div></div>';
  elements.messageList.append(row);
  elements.conversation.scrollTop = elements.conversation.scrollHeight;
  return row;
}

async function sendQuestion(question) {
  const trimmedQuestion = question.trim();
  if (!trimmedQuestion || state.isSendingMessage) return;

  state.isSendingMessage = true;
  elements.sendButton.disabled = true;
  elements.chatInput.disabled = true;
  addMessage("user", trimmedQuestion, "You");
  const typing = addTypingIndicator();

  try {
    const result = await request("/chat", {
      method: "POST",
      body: JSON.stringify({ question: trimmedQuestion, maxSources: 3 }),
    });
    typing.remove();
    const answer = result && typeof result.answer === "string"
      ? result.answer
      : "The API returned no answer.";
    const meta = Number.isFinite(result?.responseTimeMs)
      ? `Documentation Copilot · ${result.responseTimeMs} ms`
      : "Documentation Copilot";
    const sources = Array.isArray(result?.sources)
      ? result.sources.map((source) => {
        const page = Number.isInteger(source?.page) ? `, p. ${source.page}` : "";
        return `${source?.document || "Document"}${page}`;
      })
      : [];
    addMessage(
      "assistant",
      answer,
      sources.length ? `${meta} · Sources: ${sources.join("; ")}` : meta,
    );
  } catch (error) {
    typing.remove();
    addMessage("assistant", error.message, "Request failed", true);
  } finally {
    state.isSendingMessage = false;
    elements.sendButton.disabled = false;
    elements.chatInput.disabled = false;
    elements.chatInput.focus();
  }
}

function setStatus(isUp, label, details) {
  elements.sidebarStatusDot.classList.toggle("is-up", isUp);
  elements.sidebarStatusDot.classList.toggle("is-down", !isUp);
  elements.sidebarStatusLabel.textContent = label;
  elements.sidebarModel.textContent = details;
  elements.aboutApiStatus.textContent = label;
}

async function loadSystemInfo() {
  setStatus(false, "Connecting to API", "Checking services…");
  const [healthResult, infoResult] = await Promise.allSettled([
    request("/health"),
    request("/info"),
  ]);

  if (infoResult.status === "fulfilled") {
    state.systemInfo = infoResult.value;
    const model = state.systemInfo?.model || "Model not specified";
    const embeddingModel = state.systemInfo?.embeddingModel || "Not specified";
    elements.aboutChatModel.textContent = model;
    elements.aboutEmbeddingModel.textContent = embeddingModel;
    elements.playgroundModel.textContent = `Model: ${model}`;
  } else {
    elements.aboutChatModel.textContent = "Unavailable";
    elements.aboutEmbeddingModel.textContent = "Unavailable";
    elements.playgroundModel.textContent = "Model: unavailable";
  }

  if (healthResult.status === "fulfilled") {
    const health = healthResult.value || {};
    const isUp = String(health.status || "").toLowerCase() === "up";
    const details = [
      health.ollama ? `Ollama ${health.ollama}` : "",
      health.vectorStore ? `Vector store ${health.vectorStore}` : "",
    ].filter(Boolean).join(" · ") || "Service status available";
    setStatus(isUp, isUp ? "API connected" : "API reachable", details);
  } else {
    setStatus(false, "API unavailable", "Could not load service status");
  }
}

function renderDocuments(documents) {
  const safeDocuments = Array.isArray(documents) ? documents : [];
  elements.documentCount.textContent = String(safeDocuments.length);
  elements.documentsTotal.textContent = `${safeDocuments.length} ${safeDocuments.length === 1 ? "item" : "items"}`;
  elements.documentsSubtitle.textContent = safeDocuments.length
    ? `${safeDocuments.length} document${safeDocuments.length === 1 ? "" : "s"} available`
    : "Your API currently has no indexed documents.";

  if (!safeDocuments.length) {
    elements.documentList.innerHTML = '<div class="empty-documents"><span>▤</span><strong>No documents yet</strong><small>Your uploaded files will appear here when the API persists them.</small></div>';
    return;
  }

  elements.documentList.replaceChildren();
  for (const documentItem of safeDocuments) {
    const row = document.createElement("div");
    row.className = "document-row";

    const fileIcon = document.createElement("div");
    fileIcon.className = "document-file-icon";
    const extension = String(documentItem.fileName || "").split(".").pop();
    fileIcon.textContent = extension && extension !== documentItem.fileName
      ? extension.slice(0, 4).toUpperCase()
      : "DOC";

    const info = document.createElement("div");
    info.className = "document-info";
    const name = document.createElement("strong");
    name.textContent = documentItem.fileName || "Untitled document";
    const details = document.createElement("small");
    details.textContent = `${documentItem.chunkCount ?? 0} chunks · ${documentItem.indexed ? "Indexed" : "Not indexed"}`;
    info.append(name, details);

    const stateLabel = document.createElement("span");
    stateLabel.className = "document-state";
    stateLabel.textContent = documentItem.indexed ? "Indexed" : "Pending";

    const deleteButton = document.createElement("button");
    deleteButton.className = "document-delete-button";
    deleteButton.type = "button";
    deleteButton.setAttribute("aria-label", `Delete ${name.textContent}`);
    deleteButton.title = `Delete ${name.textContent}`;
    deleteButton.innerHTML = '<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M4.5 6h11M8 6V4.5h4V6m2.5 0-.6 9.2a1 1 0 0 1-1 .9H7.1a1 1 0 0 1-1-.9L5.5 6m2.5 3v4m4-4v4"/></svg>';
    deleteButton.addEventListener("click", () => deleteDocument(documentItem, deleteButton));

    row.append(fileIcon, info, stateLabel, deleteButton);
    elements.documentList.append(row);
  }
}

async function deleteDocument(documentItem, button) {
  const fileName = documentItem.fileName || "this document";
  if (!window.confirm(`Delete "${fileName}" and its indexed content? This cannot be undone.`)) {
    return;
  }

  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await request(`/documents/${encodeURIComponent(documentItem.id)}`, { method: "DELETE" });
    showToast(`Deleted ${fileName}.`);
    await loadDocuments();
  } catch (error) {
    showToast(error.message, "error");
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

async function loadDocuments() {
  elements.documentsSubtitle.textContent = "Loading your document list…";
  try {
    const documents = await request("/documents");
    renderDocuments(documents);
  } catch (error) {
    elements.documentsSubtitle.textContent = "Could not load documents.";
    elements.documentList.innerHTML = "";
    const empty = document.createElement("div");
    empty.className = "empty-documents";
    const icon = document.createElement("span");
    icon.textContent = "!";
    const label = document.createElement("strong");
    label.textContent = "Could not load documents";
    const detail = document.createElement("small");
    detail.textContent = error.message;
    empty.append(icon, label, detail);
    elements.documentList.append(empty);
    elements.documentCount.textContent = "—";
    elements.documentsTotal.textContent = "Unavailable";
  }
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

async function uploadDocument(event) {
  event.preventDefault();
  const file = elements.documentFile.files[0];
  if (!file) return;

  const formData = new FormData();
  formData.append("file", file);
  elements.uploadButton.disabled = true;
  elements.uploadButton.textContent = "Uploading…";
  elements.uploadFeedback.className = "inline-feedback";
  elements.uploadFeedback.textContent = "";

  try {
    const result = await request("/documents/upload", {
      method: "POST",
      body: formData,
    });
    const filename = result?.fileName || file.name;
    const message = result?.message || "Upload request accepted.";
    elements.uploadFeedback.className = "inline-feedback success";
    elements.uploadFeedback.textContent = `${message} (${filename}, ${formatBytes(file.size)})`;
    showToast("Upload request completed.");
    await loadDocuments();
  } catch (error) {
    elements.uploadFeedback.className = "inline-feedback error";
    elements.uploadFeedback.textContent = error.message;
    showToast(error.message, "error");
  } finally {
    elements.uploadButton.disabled = !elements.documentFile.files.length;
    elements.uploadButton.textContent = "Upload document";
  }
}

async function reindexDocuments() {
  elements.reindexButton.disabled = true;
  elements.reindexButton.textContent = "Reindexing…";
  elements.reindexResult.textContent = "";
  try {
    const result = await request("/documents/reindex", { method: "POST" });
    const documentCount = result?.indexedDocuments ?? 0;
    const chunkCount = result?.indexedChunks ?? 0;
    elements.reindexResult.textContent = `Status: ${result?.status || "complete"} · ${documentCount} documents · ${chunkCount} chunks`;
    showToast("Reindex request completed.");
    await loadDocuments();
  } catch (error) {
    elements.reindexResult.textContent = error.message;
    showToast(error.message, "error");
  } finally {
    elements.reindexButton.disabled = false;
    elements.reindexButton.textContent = "Reindex documents";
  }
}

function renderModels(data) {
  const models = Array.isArray(data?.models) ? data.models : [];
  elements.modelList.replaceChildren();
  if (!models.length) {
    const empty = document.createElement("div");
    empty.className = "empty-line";
    empty.textContent = "No models returned.";
    elements.modelList.append(empty);
    return;
  }

  for (const model of models) {
    const item = document.createElement("div");
    item.className = "model-list-item";
    const icon = document.createElement("span");
    icon.className = "model-list-icon";
    icon.textContent = "◉";
    const text = document.createElement("div");
    const name = document.createElement("strong");
    name.textContent = model.name || model.model || "Unnamed model";
    const detail = document.createElement("small");
    detail.textContent = model.details?.family || "Ollama model";
    text.append(name, detail);
    item.append(icon, text);
    elements.modelList.append(item);
  }
}

async function loadOllamaInfo() {
  elements.modelList.innerHTML = '<div class="loading-line">Loading models…</div>';
  const [tagsResult, versionResult] = await Promise.allSettled([
    request("/ollama/api/tags"),
    request("/ollama/api/version"),
  ]);

  if (tagsResult.status === "fulfilled") {
    renderModels(tagsResult.value);
  } else {
    elements.modelList.innerHTML = "";
    const error = document.createElement("div");
    error.className = "empty-line";
    error.textContent = tagsResult.reason.message;
    elements.modelList.append(error);
  }

  elements.ollamaVersion.textContent = versionResult.status === "fulfilled"
    ? versionResult.value?.version || "Not specified"
    : "Unavailable";
}

function getToolConfig(tool) {
  const configs = {
    chat: {
      path: "/ollama/api/chat",
      method: "POST",
      route: "POST /ollama/api/chat",
      label: "Prompt",
      placeholder: "Ask a question for the configured chat model",
      initial: "What is Non-RT RIC?",
      body: (value) => ({
        model: state.systemInfo?.model || "qwen2.5:3b",
        messages: [{ role: "user", content: value }],
        stream: false,
      }),
    },
    generate: {
      path: "/ollama/api/generate",
      method: "POST",
      route: "POST /ollama/api/generate",
      label: "Prompt",
      placeholder: "Enter a prompt for the generate endpoint",
      initial: "Explain the role of Non-RT RIC.",
      body: (value) => ({
        model: state.systemInfo?.model || "qwen2.5:3b",
        prompt: value,
        stream: false,
      }),
    },
    embed: {
      path: "/ollama/api/embed",
      method: "POST",
      route: "POST /ollama/api/embed",
      label: "Text to embed",
      placeholder: "Enter text to embed",
      initial: "Non-RT RIC documentation",
      body: (value) => ({
        model: state.systemInfo?.embeddingModel || "nomic-embed-text",
        input: value,
      }),
    },
  };
  return configs[tool];
}

function setPlaygroundTool(tool) {
  const config = getToolConfig(tool);
  state.activeTool = tool;
  for (const tab of elements.playgroundTabs) {
    const active = tab.dataset.tool === tool;
    tab.classList.toggle("active", active);
    tab.setAttribute("aria-selected", String(active));
  }
  elements.playgroundInputLabel.textContent = config.label;
  elements.playgroundInput.placeholder = config.placeholder;
  elements.playgroundInput.value = config.initial;
  elements.playgroundRoute.textContent = config.route;
  elements.playgroundResponse.textContent = "Choose an endpoint and send a request to see the response.";
}

async function sendPlaygroundRequest(event) {
  event.preventDefault();
  const value = elements.playgroundInput.value.trim();
  if (!value) {
    elements.playgroundInput.focus();
    return;
  }

  const config = getToolConfig(state.activeTool);
  elements.playgroundSubmit.disabled = true;
  elements.playgroundSubmit.textContent = "Sending…";
  elements.playgroundResponse.textContent = "Waiting for Ollama…";
  try {
    const response = await request(config.path, {
      method: config.method,
      body: JSON.stringify(config.body(value)),
    });
    elements.playgroundResponse.textContent = JSON.stringify(response, null, 2);
  } catch (error) {
    elements.playgroundResponse.textContent = `Request failed: ${error.message}`;
  } finally {
    elements.playgroundSubmit.disabled = false;
    elements.playgroundSubmit.textContent = "Send request";
  }
}

function autoResizeTextarea(textarea) {
  textarea.style.height = "auto";
  textarea.style.height = `${Math.min(textarea.scrollHeight, 140)}px`;
}

for (const item of elements.navItems) {
  item.addEventListener("click", () => setView(item.dataset.view));
}

document.querySelector("#new-chat-button").addEventListener("click", () => {
  elements.messageList.replaceChildren();
  elements.welcome.hidden = false;
  elements.chatInput.value = "";
  autoResizeTextarea(elements.chatInput);
  setView("chat-view");
  elements.chatInput.focus();
});

document.querySelectorAll("[data-prompt]").forEach((button) => {
  button.addEventListener("click", () => {
    elements.chatInput.value = button.dataset.prompt;
    autoResizeTextarea(elements.chatInput);
    elements.chatInput.focus();
  });
});

elements.chatForm.addEventListener("submit", (event) => {
  event.preventDefault();
  const question = elements.chatInput.value;
  elements.chatInput.value = "";
  autoResizeTextarea(elements.chatInput);
  sendQuestion(question);
});

elements.chatInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey) {
    event.preventDefault();
    elements.chatForm.requestSubmit();
  }
});
elements.chatInput.addEventListener("input", () => autoResizeTextarea(elements.chatInput));

document.querySelector("#upload-form").addEventListener("submit", uploadDocument);
elements.documentFile.addEventListener("change", () => {
  const file = elements.documentFile.files[0];
  elements.fileLabel.textContent = file ? file.name : "Click to choose a file";
  elements.fileDrop.classList.toggle("has-file", Boolean(file));
  elements.uploadButton.disabled = !file;
  elements.uploadFeedback.textContent = file ? formatBytes(file.size) : "";
  elements.uploadFeedback.className = "inline-feedback";
});
document.querySelector("#refresh-documents-button").addEventListener("click", loadDocuments);
elements.reindexButton.addEventListener("click", reindexDocuments);

document.querySelector("#refresh-status-button").addEventListener("click", loadSystemInfo);
document.querySelector("#refresh-models-button").addEventListener("click", loadOllamaInfo);
elements.playgroundTabs.forEach((tab) => {
  tab.addEventListener("click", () => setPlaygroundTool(tab.dataset.tool));
});
elements.playgroundForm.addEventListener("submit", sendPlaygroundRequest);

document.querySelector("#mobile-menu-button").addEventListener("click", (event) => {
  const isOpen = elements.sidebar.classList.toggle("is-open");
  event.currentTarget.setAttribute("aria-expanded", String(isOpen));
});

const aboutDialog = elements.aboutDialog;
document.querySelector("#about-button").addEventListener("click", () => aboutDialog.showModal());
document.querySelector("#close-about-button").addEventListener("click", () => aboutDialog.close());
aboutDialog.addEventListener("click", (event) => {
  if (event.target === aboutDialog) aboutDialog.close();
});

document.addEventListener("keydown", (event) => {
  if (event.key === "Escape") elements.sidebar.classList.remove("is-open");
});

setPlaygroundTool("chat");
loadSystemInfo();
loadDocuments();