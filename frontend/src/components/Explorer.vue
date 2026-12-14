<script setup lang="ts">
import { computed, ref, watch } from "vue";
import {
  NButton,
  NDropdown,
  NEmpty,
  NIcon,
  NInput,
  NModal,
  NSelect,
  NSpin,
  NTag,
  NText,
  NTooltip,
  useDialog,
  useMessage,
} from "naive-ui";
import { ArrowCollapseAll20Regular, CheckboxChecked20Regular, Target20Regular } from "@vicons/fluent";
import { ArchiveService, EditorService } from "../../bindings/pvfine/services";
import type { FileRegistration, TreeTag, TreeNode } from "../../bindings/pvfine/services/models";
import { useArchiveStore } from "../stores/archive";
import { useExplorerStore, type SearchItem, type TreeItem } from "../stores/explorer";
import { useEditorStore } from "../stores/editor";
import { useFileSetStore, type FileSetEntry } from "../stores/fileSets";
import { useBookmarkStore, type BookmarkInput } from "../stores/bookmarks";
import { useBatchStore } from "../stores/batch";
import { useImportStore } from "../stores/import";
import { useExportStore } from "../stores/export";
import { useSettingsStore } from "../stores/settings";
import { useRuleEditorStore } from "../stores/ruleEditor";
import FileTree from "./FileTree.vue";

const ruleEditor = useRuleEditorStore();
const archive = useArchiveStore();
const explorer = useExplorerStore();
const editor = useEditorStore();
const fileSets = useFileSetStore();
const bookmarks = useBookmarkStore();
const batch = useBatchStore();
const importer = useImportStore();
const settings = useSettingsStore();
const message = useMessage();
const dialog = useDialog();

const searchInput = ref("");
const fileTreeRef = ref<{ collapseAll: () => void } | null>(null);
const showCheckboxes = ref(false);
const adding = ref(false);
const bookmarking = ref(false);
const exporting = ref(false);
const copying = ref(false);
const batching = ref(false);
const creating = ref(false);
const duplicating = ref(false);
const deleting = ref(false);
const newFileVisible = ref(false);
const newFileParent = ref("");
const newFileName = ref("");
const newFileType = ref(1);
const newFileError = ref("");
const contextMenu = ref({
  show: false,
  x: 0,
  y: 0,
  items: [] as TreeItem[],
  anchor: null as TreeItem | null,
});
const searchTreeItems = computed(() => buildSearchTree(explorer.hits));
const visibleTreeItems = computed(() =>
  explorer.mode === "search" ? searchTreeItems.value : explorer.roots
);
const treeKey = computed(() => `${explorer.mode}:${explorer.query}:${explorer.revision}`);
const newFileTypeOptions = [
  { label: "脚本（DataType 1）", value: 1 },
  { label: "文本（DataType 3）", value: 3 },
];
const copyBusy = computed(
  () =>
    creating.value ||
    duplicating.value ||
    deleting.value ||
    adding.value ||
    exporting.value ||
    copying.value ||
    batching.value ||
    importer.running ||
    !archive.open
);
const copyMenuDisabled = computed(
  () => copyBusy.value || contextMenu.value.items.length === 0
);
// ID 与名称都来自语义搜索索引，索引未就绪时没有可复制的值。
const copyIndexDisabled = computed(() => copyMenuDisabled.value || !archive.indexReady);
const contextMenuOptions = computed(() => [
  {
    label: "新建文件",
    key: "new-file",
    disabled:
      creating.value ||
      duplicating.value ||
      deleting.value ||
      adding.value ||
      exporting.value ||
      copying.value ||
      batching.value ||
      importer.running ||
      !archive.open,
  },
  {
    label: "导入文件…",
    key: "import",
    disabled:
      creating.value ||
      duplicating.value ||
      deleting.value ||
      adding.value ||
      exporting.value ||
      copying.value ||
      batching.value ||
      importer.running ||
      !archive.open,
  },
  {
    label: "创建副本",
    key: "duplicate-files",
    disabled: copyMenuDisabled.value,
  },
  {
    label: "删除文件",
    key: "delete",
    disabled: copyMenuDisabled.value,
  },
  {
    type: "divider",
    key: "divider",
  },
  {
    label: "导出文件",
    key: "export",
    disabled: copyMenuDisabled.value,
  },
  {
    label: "复制",
    key: "copy",
    disabled: copyMenuDisabled.value,
    children: [
      {
        label: "文件路径",
        key: "copy-paths",
      },
      {
        label: "ID",
        key: "copy-ids",
        disabled: copyIndexDisabled.value,
      },
      {
        label: "名称",
        key: "copy-names",
        disabled: copyIndexDisabled.value,
      },
    ],
  },
  {
    label: `加入“${fileSets.activeSet?.name ?? "当前文件集"}”`,
    key: "add",
    disabled: copyMenuDisabled.value,
  },
  {
    label: "加入当前书签簿",
    key: "bookmark-add",
    disabled:
      creating.value ||
      duplicating.value ||
      deleting.value ||
      adding.value ||
      exporting.value ||
      copying.value ||
      batching.value ||
      bookmarking.value ||
      importer.running ||
      !archive.open ||
      contextMenu.value.items.length === 0,
  },
  {
    label: "批量处理…",
    key: "batch",
    disabled: copyMenuDisabled.value,
  },
  { type: "divider", key: "rule-divider" },
  { label: "标注规则…", key: "annotation-rules", disabled: contextMenu.value.items.length !== 1 },
  { label: "渲染规则…", key: "rendering-rules", disabled: contextMenu.value.items.length !== 1 },
]);

watch(
  () => archive.info?.path ?? "",
  async (archivePath) => {
    if (archivePath) {
      explorer.reset();
      searchInput.value = "";
      await explorer.loadRoots();
    } else {
      explorer.reset();
    }
  }
);

async function submitSearch(event: KeyboardEvent): Promise<void> {
  if (event.isComposing || !archive.open) return;
  if (archive.indexReady) {
    await explorer.search(searchInput.value);
    return;
  }
  if (archive.indexStatus.stage !== "file-index") return;
  const query = searchInput.value.trim();
  if (!query) return;
  const archivePath = archive.info?.path ?? "";
  try {
    const nodes = (await ArchiveService.ResolveFiles([query])) ?? [];
    if (archive.info?.path !== archivePath) return;
    const file = nodes.find((node) => node && !node.isDir);
    if (!file) {
      message.info("目录索引完成前，请输入完整文件路径");
      return;
    }
    await editor.openFile(file.fileIndex);
  } catch (error: any) {
    if (archive.info?.path === archivePath) {
      message.error(`打开文件失败: ${error?.message ?? error}`);
    }
  }
}

function clearSearch(): void {
  searchInput.value = "";
  explorer.clearSearch();
}

function toggleExactMatch(): void {
  void explorer.setExactMatch(!explorer.exactMatch);
}

function collapseAllDirectories(): void {
  fileTreeRef.value?.collapseAll();
}

async function onTreeLoad(item: TreeItem): Promise<void> {
  await explorer.loadChildren(item);
}

function onTreeOpen(item: TreeItem): void {
  if (item && !item.isDir) {
    explorer.selectPath(item.key);
    void editor.openFile(item.fileIndex);
  }
}

function onTreeSelect(item: TreeItem): void {
  explorer.selectPath(item.key);
}

function hideContextMenu(): void {
  contextMenu.value.show = false;
  contextMenu.value.items = [];
  contextMenu.value.anchor = null;
}

function onTreeContextMenu(
  event: MouseEvent,
  item: TreeItem | null,
  items: TreeItem[]
): void {
  if (!archive.open) {
    hideContextMenu();
    return;
  }
  contextMenu.value = {
    show: true,
    x: event.clientX,
    y: event.clientY,
    items: item ? items : [],
    anchor: item,
  };
}

function parentDirectory(item: TreeItem | null): string {
  if (!item) return "";
  if (item.isDir) return item.key;
  const slash = item.key.lastIndexOf("/");
  return slash >= 0 ? item.key.slice(0, slash) : "";
}

function openNewFileDialog(item: TreeItem | null): void {
  newFileParent.value = parentDirectory(item);
  newFileName.value = "";
  newFileType.value = 1;
  newFileError.value = "";
  newFileVisible.value = true;
  hideContextMenu();
}

function closeNewFileDialog(): void {
  if (creating.value) return;
  newFileVisible.value = false;
  newFileError.value = "";
}

/**
 * 归一化新建文件路径：与后端 normalizeNewFilePath 保持一致。
 * 输入中出现的目录不需要预先存在，后端会按路径补建目录。
 */
function normalizeNewFilePath(raw: string): string | null {
  const path = raw.trim().replaceAll("\\", "/").replace(/^\/+|\/+$/g, "");
  if (!path) return null;
  const parts = path.split("/");
  if (parts.some((part) => !part || part === "." || part === "..")) return null;
  return parts.join("/");
}

async function submitNewFile(): Promise<void> {
  if (creating.value) return;
  const name = normalizeNewFilePath(newFileName.value);
  if (!name) {
    newFileError.value = "路径无效：不能为空，且不能包含空段、. 或 ..";
    return;
  }

  const path = newFileParent.value ? `${newFileParent.value}/${name}` : name;
  creating.value = true;
  newFileError.value = "";
  try {
    const node = await ArchiveService.CreateFile(path, newFileType.value);
    if (!node) throw new Error("后端未返回新文件信息");
    newFileVisible.value = false;
    await archive.refreshInfo();
    await explorer.reload();
    if (explorer.mode === "tree") await explorer.revealPath(node.path);
    else explorer.selectPath(node.path);
    await editor.openFile(node.fileIndex);
    message.success(`已新建文件 ${node.path}`);
  } catch (error: any) {
    newFileError.value = String(error?.message ?? error);
  } finally {
    creating.value = false;
  }
}

function serviceEntry(node: TreeNode): FileSetEntry {
  const names = [
    ...new Set((node.tags ?? []).map((tag) => tag.name.trim()).filter(Boolean)),
  ];
  return {
    fileIndex: node.fileIndex,
    path: node.path,
    name: names.join(" / ") || node.name || node.path.slice(node.path.lastIndexOf("/") + 1),
    ids: [...new Set((node.tags ?? []).map((tag) => tag.id).filter(Boolean))],
    size: node.size,
    dataType: node.dataType,
    icon: node.icon ?? null,
    fieldImage: node.fieldImage ?? null,
  };
}

function appendSearchPaths(item: TreeItem, paths: string[], seen: Set<string>): void {
  if (!item.isDir) {
    if (item.fileIndex >= 0 && !seen.has(item.key)) {
      seen.add(item.key);
      paths.push(item.key);
    }
    return;
  }
  for (const child of item.children ?? []) appendSearchPaths(child, paths, seen);
}

async function collectFilePaths(items: TreeItem[]): Promise<string[]> {
  const paths: string[] = [];
  const seen = new Set<string>();
  const appendPath = (path: string) => {
    if (!seen.has(path)) {
      seen.add(path);
      paths.push(path);
    }
  };
  const directoryRequests = new Map<string, Promise<TreeNode[]>>();

  for (const item of items) {
    if (!item.isDir) {
      if (item.fileIndex >= 0) appendPath(item.key);
      continue;
    }
    if (explorer.mode === "search") {
      appendSearchPaths(item, paths, seen);
      continue;
    }
    let request = directoryRequests.get(item.key);
    if (!request) {
      request = ArchiveService.ListDescendantFiles(item.key).then(
        (nodes) =>
          (nodes ?? []).filter(
            (node): node is TreeNode => !!node && !node.isDir && node.fileIndex >= 0
          )
      );
      directoryRequests.set(item.key, request);
    }
    for (const node of await request) appendPath(node.path);
  }
  return paths;
}

async function collectExportScopes(items: TreeItem[]): Promise<string[]> {
  if (explorer.mode === "search") return collectFilePaths(items);
  return [...new Set(items.map((item) => item.key).filter(Boolean))];
}

async function collectNodes(items: TreeItem[]): Promise<TreeNode[]> {
  const paths = await collectFilePaths(items);
  const nodes = await ArchiveService.ResolveFiles(paths);
  return (nodes ?? []).filter(
    (node): node is TreeNode => !!node && !node.isDir && node.fileIndex >= 0
  );
}

async function collectFiles(items: TreeItem[]): Promise<FileSetEntry[]> {
  return (await collectNodes(items)).map(serviceEntry);
}

/** 取出选中文件在索引中登记的 ID 或名称，按值去重并保持归档顺序。 */
function collectIndexValues(nodes: TreeNode[], pick: (tag: TreeTag) => string): string[] {
  const values: string[] = [];
  const seen = new Set<string>();
  for (const node of nodes) {
    for (const tag of node.tags ?? []) {
      const value = pick(tag).trim();
      if (!value || seen.has(value)) continue;
      seen.add(value);
      values.push(value);
    }
  }
  return values;
}

type DeleteDecision = "sync" | "files-only" | "cancel";

function confirmDelete(
  fileCount: number,
  files: FileSetEntry[],
  registrations: FileRegistration[]
): Promise<DeleteDecision> {
  const preview = files
    .slice(0, 3)
    .map((file) => file.path)
    .join("、");
  const fileSuffix = fileCount > 3 ? ` 等 ${fileCount} 个文件` : "";
  const registrationPreview = registrations
    .slice(0, 3)
    .map((registration) => `${registration.listPath}（ID ${registration.id}）`)
    .join("、");
  const registrationSuffix = registrations.length > 3 ? ` 等 ${registrations.length} 条` : "";

  return new Promise((resolve) => {
    let settled = false;
    const finish = (value: DeleteDecision) => {
      if (settled) return;
      settled = true;
      resolve(value);
    };
    const hasRegistrations = registrations.length > 0;
    dialog.warning({
      title: "删除文件",
      content: hasRegistrations
        ? `确定删除 ${preview}${fileSuffix}吗？发现 ${registrations.length} 条注册项（${registrationPreview}${registrationSuffix}）。是否同步从 lst 中删除？`
        : `确定删除 ${preview}${fileSuffix}吗？删除只会修改当前归档内存，保存后才写入磁盘。`,
      positiveText: hasRegistrations ? "同步删除注册项" : "删除",
      negativeText: hasRegistrations ? "仅删除文件" : "取消",
      onPositiveClick: () => finish(hasRegistrations ? "sync" : "files-only"),
      onNegativeClick: () => finish(hasRegistrations ? "files-only" : "cancel"),
      onClose: () => finish("cancel"),
    });
  });
}

async function onDeleteSelected(items: TreeItem[]): Promise<void> {
  if (deleting.value) return;
  const selectedItems = [...items];
  hideContextMenu();
  deleting.value = true;
  try {
    const files = await collectFiles(selectedItems);
    const indexes = [...new Set(files.map((file) => file.fileIndex).filter((index) => index >= 0))];
    if (indexes.length === 0) {
      message.info("选中的目录中没有文件");
      return;
    }
    const registrations = ((await ArchiveService.FindFileRegistrations(indexes)) ?? []).filter(
      (registration): registration is FileRegistration => !!registration
    );
    const decision = await confirmDelete(indexes.length, files, registrations);
    if (decision === "cancel") return;

    const removed = await ArchiveService.DeleteFilesWithRegistrations(
      indexes,
      decision === "sync"
    );
    await editor.refreshAfterArchiveChange(
      decision === "sync" ? registrations.map((registration) => registration.listPath) : []
    );
    await archive.refreshInfo();
    await explorer.reload();
    const registrationMessage =
      decision === "sync" ? `，同步删除 ${registrations.length} 条注册项` : "";
    message.success(
      `已删除 ${removed?.length ?? indexes.length} 个文件${registrationMessage}`
    );
  } catch (error: any) {
    message.error(`删除文件失败: ${error?.message ?? error}`);
  } finally {
    deleting.value = false;
  }
}

async function writeClipboardText(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch {
      // 某些桌面 WebView 不允许直接访问 Clipboard API，继续使用兼容方案。
    }
  }

  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  const copied = document.execCommand("copy");
  textarea.remove();
  if (!copied) throw new Error("系统剪贴板不可用");
}

type CopyKind = "paths" | "ids" | "names";

const copyKindLabels: Record<CopyKind, string> = {
  paths: "文件路径",
  ids: "ID",
  names: "名称",
};

async function onCopy(kind: CopyKind, items: TreeItem[]): Promise<void> {
  if (copying.value) return;
  const archivePath = archive.info?.path ?? "";
  const session = fileSets.sessionId;
  hideContextMenu();
  copying.value = true;
  try {
    const nodes = await collectNodes(items);
    if (session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    const values =
      kind === "paths"
        ? nodes.map((node) => node.path)
        : collectIndexValues(nodes, (tag) => (kind === "ids" ? tag.id : tag.name));
    if (values.length === 0) {
      message.info(
        kind === "paths" ? "选中的目录中没有文件" : `选中的文件在索引中没有登记${copyKindLabels[kind]}`
      );
      return;
    }
    await writeClipboardText(values.join("\n"));
    message.success(`已复制 ${values.length} 个${copyKindLabels[kind]}`);
  } catch (error: any) {
    if (session === fileSets.sessionId && archive.info?.path === archivePath) {
      message.error(`复制${copyKindLabels[kind]}失败: ${error?.message ?? error}`);
    }
  } finally {
    copying.value = false;
  }
}

function confirmBulkDuplicate(count: number): Promise<boolean> {
  return new Promise((resolve) => {
    let settled = false;
    const finish = (value: boolean) => {
      if (settled) return;
      settled = true;
      resolve(value);
    };
    dialog.warning({
      title: "批量创建副本",
      content: `将为选中的 ${count} 个文件在原目录下创建副本，确认继续吗？`,
      positiveText: "创建副本",
      negativeText: "取消",
      onPositiveClick: () => finish(true),
      onNegativeClick: () => finish(false),
      onClose: () => finish(false),
    });
  });
}

async function onDuplicateFiles(items: TreeItem[]): Promise<void> {
  if (duplicating.value) return;
  const archivePath = archive.info?.path ?? "";
  const session = fileSets.sessionId;
  hideContextMenu();
  duplicating.value = true;
  try {
    const nodes = await collectNodes(items);
    if (session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    if (nodes.length === 0) {
      message.info("选中的目录中没有可复制的文件");
      return;
    }
    if (nodes.length > 50) {
      const confirmed = await confirmBulkDuplicate(nodes.length);
      if (!confirmed || session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    }
    const created = (await ArchiveService.CopyFiles(nodes.map((node) => node.fileIndex))) ?? [];
    const copied = created.filter((node): node is TreeNode => !!node);
    if (copied.length === 0) return;
    await editor.refreshAfterArchiveChange([]);
    await archive.refreshInfo();
    await explorer.reload();
    await editor.openFile(copied[0].fileIndex);
    message.success(
      copied.length === 1
        ? `已创建副本 ${copied[0].path}`
        : `已创建 ${copied.length} 个文件副本`
    );
  } catch (error: any) {
    if (session === fileSets.sessionId && archive.info?.path === archivePath) {
      message.error(`创建副本失败: ${error?.message ?? error}`);
    }
  } finally {
    duplicating.value = false;
  }
}

function bookmarkInputs(items: TreeItem[]): BookmarkInput[] {
  const result: BookmarkInput[] = [];
  const seen = new Set<string>();
  for (const item of items) {
    if (item.isDir || item.fileIndex < 0) continue;
    const path = bookmarks.normalizePath(item.key);
    if (!path || seen.has(path)) continue;
    seen.add(path);
    result.push({
      path,
      name: item.label || path.slice(path.lastIndexOf("/") + 1),
      fileIndex: item.fileIndex,
    });
  }
  return result;
}

function confirmBuiltinBookmarkCopy(): Promise<boolean> {
  const active = bookmarks.activeBook;
  if (!active || active.editable) return Promise.resolve(true);
  return new Promise((resolve) => {
    let settled = false;
    const finish = (value: boolean) => {
      if (settled) return;
      settled = true;
      resolve(value);
    };
    dialog.warning({
      title: "内置书签簿不可编辑",
      content: `将复制“${active.name}”为新的可编辑书签簿，并把本次选择加入副本。继续吗？`,
      positiveText: "复制并加入",
      negativeText: "取消",
      onPositiveClick: () => finish(!!bookmarks.copyBook(active.id)),
      onNegativeClick: () => finish(false),
      onClose: () => finish(false),
    });
  });
}

async function onBookmarkSelected(items: TreeItem[]): Promise<void> {
  if (bookmarking.value) return;
  const selectedItems = [...items];
  const session = bookmarks.sessionId;
  const archivePath = archive.info?.path ?? "";
  hideContextMenu();
  bookmarking.value = true;
  try {
    await bookmarks.load();
    if (session !== bookmarks.sessionId || archive.info?.path !== archivePath) return;
    const entries = bookmarkInputs(selectedItems);
    if (entries.length === 0) {
      message.info("请选择文件节点加入书签");
      return;
    }
    if (!(await confirmBuiltinBookmarkCopy())) return;
    if (session !== bookmarks.sessionId || archive.info?.path !== archivePath) return;
    const result = bookmarks.addEntries(entries);
    if (result.added === 0) {
      message.info("选中的文件已在当前书签分组中");
      return;
    }
    const duplicateText = result.skipped > 0 ? `，跳过 ${result.skipped} 个重复项` : "";
    message.success(`已加入 ${result.added} 个书签${duplicateText}`);
  } catch (error: any) {
    if (session === bookmarks.sessionId && archive.info?.path === archivePath) {
      message.error(`加入书签失败: ${error?.message ?? error}`);
    }
  } finally {
    bookmarking.value = false;
  }
}

async function onContextMenuSelect(key: string | number): Promise<void> {
  if (key === "annotation-rules" || key === "rendering-rules") {
    const item = contextMenu.value.items[0];
    if (item && contextMenu.value.items.length === 1) ruleEditor.open({category:key === "annotation-rules" ? "annotations" : "rendering", path:item.key, directory:item.isDir, section:""});
    hideContextMenu(); return;
  }
  if (key === "new-file") {
    openNewFileDialog(contextMenu.value.anchor);
    return;
  }
  if (key === "import") {
    const targetDir = parentDirectory(contextMenu.value.anchor);
    hideContextMenu();
    importer.open(targetDir);
    return;
  }
  if (key === "duplicate-files") {
    await onDuplicateFiles(contextMenu.value.items);
    return;
  }
  if (key === "delete") {
    void onDeleteSelected(contextMenu.value.items);
    return;
  }
  if (key === "export") {
    await onExportSelected(contextMenu.value.items);
    return;
  }
  if (key === "copy-paths") {
    await onCopy("paths", contextMenu.value.items);
    return;
  }
  if (key === "copy-ids") {
    await onCopy("ids", contextMenu.value.items);
    return;
  }
  if (key === "copy-names") {
    await onCopy("names", contextMenu.value.items);
    return;
  }
  if (key === "bookmark-add") {
    await onBookmarkSelected(contextMenu.value.items);
    return;
  }
  if (key === "batch") {
    await onBatchSelected(contextMenu.value.items);
    return;
  }
  if (key !== "add" || adding.value) return;
  const selectedItems = contextMenu.value.items;
  const archivePath = archive.info?.path ?? "";
  const session = fileSets.sessionId;
  hideContextMenu();
  adding.value = true;
  try {
    const entries = await collectFiles(selectedItems);
    if (session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    const result = fileSets.addEntries(entries);
    if (result.added === 0 && result.skipped === 0) {
      message.info("选中的目录中没有文件");
      return;
    }
    const duplicateText = result.skipped > 0 ? `，跳过 ${result.skipped} 个重复项` : "";
    message.success(`已加入 ${result.added} 个文件${duplicateText}`);
  } catch (error: any) {
    if (session === fileSets.sessionId && archive.info?.path === archivePath) {
      message.error(`加入文件集失败: ${error?.message ?? error}`);
    }
  } finally {
    adding.value = false;
  }
}

async function onBatchSelected(items: TreeItem[]): Promise<void> {
  if (batching.value) return;
  const selectedItems = [...items];
  const archivePath = archive.info?.path ?? "";
  const session = fileSets.sessionId;
  hideContextMenu();
  batching.value = true;
  try {
    const paths = await collectFilePaths(selectedItems);
    if (session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    if (paths.length === 0) {
      message.info("选中的目录中没有文件");
      return;
    }
    batch.open(paths, `资源管理器选择（${paths.length} 个文件）`);
  } catch (error: any) {
    if (session === fileSets.sessionId && archive.info?.path === archivePath) {
      message.error(`打开批处理失败: ${error?.message ?? error}`);
    }
  } finally {
    batching.value = false;
  }
}

async function onExportSelected(items: TreeItem[]): Promise<void> {
  if (exporting.value) return;
  const archivePath = archive.info?.path ?? "";
  const session = fileSets.sessionId;
  hideContextMenu();
  exporting.value = true;
  try {
    const scopes = await collectExportScopes(items);
    if (session !== fileSets.sessionId || archive.info?.path !== archivePath) return;
    if (scopes.length === 0) {
      message.info("选中的目录中没有文件");
      return;
    }
    const path = await useExportStore().open({ source: "selection", scopes, commitId: "" }, "导出选中文件");
    if (path) message.success(`已导出选中文件到 ${path}`);
  } catch (error: any) {
    if (session === fileSets.sessionId && archive.info?.path === archivePath) {
      if (!isCancel(error)) message.error(`导出失败: ${error?.message ?? error}`);
    }
  } finally {
    exporting.value = false;
  }
}

function isCancel(error: any): boolean {
  return String(error?.message ?? error).toLowerCase().includes("cancel");
}

function buildSearchTree(items: SearchItem[]): TreeItem[] {
  const roots: TreeItem[] = [];
  const nodesByPath = new Map<string, TreeItem>();

  for (const item of items) {
    const parts = item.path
      .replaceAll("\\", "/")
      .split("/")
      .filter(Boolean);
    if (parts.length === 0) continue;

    let children = roots;
    let parentPath = "";
    for (const part of parts.slice(0, -1)) {
      const path = parentPath ? `${parentPath}/${part}` : part;
      let directory = nodesByPath.get(path);
      if (!directory) {
        directory = {
          key: path,
          label: part,
          isDir: true,
          isLeaf: false,
          children: [],
          fileIndex: -1,
          size: 0,
          dataType: 0,
          childCount: 0,
          changeKind: "",
          tags: [],
          annotations: item.pathAnnotations[path] ?? [],
          icon: null,
          fieldImage: null,
        };
        nodesByPath.set(path, directory);
        children.push(directory);
      }
      children = directory.children ?? [];
      parentPath = path;
    }

    const filePath = parts.join("/");
    let file = nodesByPath.get(filePath);
    if (!file) {
      file = {
        key: filePath,
        label: parts[parts.length - 1],
        isDir: false,
        isLeaf: true,
        children: [],
        fileIndex: item.fileIndex,
        size: item.size,
        dataType: item.dataType,
        childCount: 0,
        changeKind: item.changeKind,
        tags: [],
        annotations: item.annotations,
        icon: item.icon,
        fieldImage: item.fieldImage,
      };
      nodesByPath.set(filePath, file);
      children.push(file);
    }

    if (file.annotations.length === 0 && item.annotations.length > 0) {
      file.annotations = item.annotations;
    }
    if (!file.icon && item.icon) file.icon = item.icon;
    if (!file.fieldImage && item.fieldImage) file.fieldImage = item.fieldImage;

    if (item.category !== "file") {
      file.tags.push({
        id: item.id,
        name: item.label,
        category: item.category,
        rarity: item.rarity,
      });
    }
  }

  sortTree(roots);
  return roots;
}

function sortTree(items: TreeItem[]): void {
  items.sort((a, b) => {
    if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
    return a.label < b.label ? -1 : a.label > b.label ? 1 : 0;
  });
  for (const item of items) {
    if (item.children) sortTree(item.children);
  }
}
</script>

<template>
  <div class="explorer">
    <div class="exp-search">
      <NTooltip trigger="hover">
        <template #trigger>
          <NButton
            quaternary
            circle
            size="small"
            class="collapse-all"
            :disabled="!archive.open"
            aria-label="收起所有目录"
            @click="collapseAllDirectories"
          >
            <template #icon><NIcon><ArrowCollapseAll20Regular /></NIcon></template>
          </NButton>
        </template>
        收起所有目录
      </NTooltip>
      <NTooltip trigger="hover">
        <template #trigger>
          <NButton
            quaternary
            circle
            size="small"
            :type="showCheckboxes ? 'primary' : 'default'"
            :disabled="!archive.open"
            :aria-label="showCheckboxes ? '隐藏复选框' : '显示复选框'"
            :aria-pressed="showCheckboxes"
            @click="showCheckboxes = !showCheckboxes"
          >
            <template #icon><NIcon><CheckboxChecked20Regular /></NIcon></template>
          </NButton>
        </template>
        {{ showCheckboxes ? '隐藏复选框' : '显示复选框' }}
      </NTooltip>
      <NInput
        v-model:value="searchInput"
        :placeholder="archive.indexReady ? '搜索路径、名称或 id（支持 *、?）…' : archive.indexStatus.stage === 'file-index' ? '输入完整文件路径可提前打开…' : '索引完成后可搜索路径、名称或 id…'"
        clearable
        size="small"
        :disabled="!archive.open"
        :readonly="!archive.indexReady && archive.indexStatus.stage !== 'file-index'"
        @clear="clearSearch"
        @keydown.enter.prevent="submitSearch"
      >
        <template #suffix>
          <NTooltip trigger="hover">
            <template #trigger>
              <NButton
                text
                circle
                size="tiny"
                :type="explorer.exactMatch ? 'primary' : 'default'"
                class="exact-toggle"
                :class="{ 'exact-toggle--active': explorer.exactMatch }"
                :disabled="!archive.open"
                aria-label="切换精确匹配"
                :aria-pressed="explorer.exactMatch"
                @click.stop="toggleExactMatch"
              >
                <template #icon><NIcon><Target20Regular /></NIcon></template>
              </NButton>
            </template>
            {{ explorer.exactMatch ? "关闭精确匹配" : "启用精确匹配" }}
          </NTooltip>
        </template>
      </NInput>
    </div>

    <NSpin
      class="exp-spin"
      :show="archive.loading || explorer.searching || adding || exporting || copying || batching || bookmarking || importer.running || creating || deleting"
    >
      <div class="exp-body">
        <!-- 空态 -->
        <NEmpty
          v-if="!archive.open"
          description="未打开归档"
          class="exp-empty"
          size="small"
        />

        <template v-else>
          <div v-if="explorer.mode === 'search'" class="search-meta">
            <NTag size="tiny" :bordered="false">命中 {{ explorer.hits.length.toLocaleString() }} 条</NTag>
            <NButton quaternary size="tiny" @click="clearSearch">返回目录</NButton>
          </div>
          <NEmpty
            v-if="explorer.mode === 'search' && !explorer.searching && !searchTreeItems.length"
            description="无匹配结果"
            size="small"
            class="exp-empty"
          />
          <NEmpty
            v-else-if="explorer.mode === 'tree' && !explorer.roots.length && archive.indexing"
            :description="archive.indexStatus.stage === 'file-index' ? '正在构建文件目录索引…' : '正在准备搜索索引…'"
            class="exp-empty"
            size="small"
          />
          <NEmpty
            v-else-if="explorer.mode === 'tree' && !explorer.roots.length && archive.indexStatus.state === 'error'"
            :description="archive.indexStatus.error || '文件索引构建失败'"
            class="exp-empty"
            size="small"
          />
          <div v-else class="tree-viewport">
            <FileTree
              ref="fileTreeRef"
              :key="treeKey"
              :items="visibleTreeItems"
              :expand-all="explorer.mode === 'search'"
              :show-checkboxes="showCheckboxes"
              :open-mode="settings.explorerOpenMode"
              :selected-key="explorer.selectedKey"
              :reveal-request="explorer.revealRequest"
              :load-children="onTreeLoad"
              @open="onTreeOpen"
              @select="onTreeSelect"
              @deselect="explorer.clearSelection()"
              @reveal-consumed="explorer.consumeRevealRequest()"
              @contextmenu="onTreeContextMenu"
            />
          </div>
          <div v-if="explorer.mode === 'search' && explorer.nextCursor >= 0" class="load-more">
            <NButton size="tiny" quaternary :loading="explorer.searching" @click="explorer.loadMore()">
              加载更多
            </NButton>
          </div>
        </template>
      </div>
    </NSpin>
    <NDropdown
      trigger="manual"
      placement="bottom-start"
      :show="contextMenu.show"
      :x="contextMenu.x"
      :y="contextMenu.y"
      :options="contextMenuOptions"
      @select="onContextMenuSelect"
      @clickoutside="hideContextMenu"
    />
    <NModal
      :show="newFileVisible"
      preset="card"
      title="新建文件"
      :style="{ width: 'min(420px, calc(100vw - 48px))' }"
      :mask-closable="false"
      @update:show="(show) => !show && closeNewFileDialog()"
    >
      <div class="new-file-form">
        <NText depth="3">
          创建位置：{{ newFileParent ? `${newFileParent}/` : "归档根目录/" }}
        </NText>
        <NInput
          v-model:value="newFileName"
          autofocus
          placeholder="输入文件名或相对路径，例如 dir/new.equ"
          :disabled="creating"
          :status="newFileError ? 'error' : undefined"
          @keydown.enter.prevent="submitNewFile"
        />
        <NSelect
          v-model:value="newFileType"
          :options="newFileTypeOptions"
          :disabled="creating"
        />
        <NText v-if="newFileError" type="error">{{ newFileError }}</NText>
      </div>
      <template #footer>
        <div class="new-file-modal-footer">
          <NButton quaternary :disabled="creating" @click="closeNewFileDialog">取消</NButton>
          <NButton type="primary" :loading="creating" @click="submitNewFile">创建</NButton>
        </div>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.exp-spin,
.exp-spin :deep(.n-spin-container),
.exp-spin :deep(.n-spin-content) {
  flex: 1;
  height: 100%;
  min-width: 0;
  min-height: 0;
}
.exp-spin {
  display: flex;
}
.exp-spin :deep(.n-spin-container) {
  display: flex;
  flex-direction: column;
}
.exp-spin :deep(.n-spin-content) {
  display: flex;
  flex-direction: column;
}
.explorer {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  border-right: 1px solid var(--pvf-border-normal);
}
.exp-search {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px;
  flex-shrink: 0;
}
.exp-search :deep(.n-input) {
  flex: 1;
  min-width: 0;
}
.collapse-all {
  flex-shrink: 0;
  color: var(--pvf-text-muted);
}
.exact-toggle {
  color: var(--pvf-text-muted);
}
.exact-toggle--active {
  color: var(--pvf-primary-hover);
  background: var(--pvf-primary-selected);
}
.index-status {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 18px;
  margin-top: 4px;
  color: var(--pvf-text-muted);
  font-size: 11px;
  line-height: 18px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.index-status--error {
  color: var(--pvf-error);
}
.exp-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.tree-viewport {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  overflow: auto;
}
.exp-empty {
  margin-top: 80px;
}
.new-file-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.new-file-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
.search-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 8px;
}
.load-more {
  display: flex;
  justify-content: center;
  padding: 6px 0 10px;
}
</style>
