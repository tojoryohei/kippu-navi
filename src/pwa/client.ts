import {
  standalone,
  workerRequest,
  describeError,
  type ErrorDetail,
  type ReleaseStatus,
} from "./status";
function updateManifest() {
  const link = document.querySelector<HTMLLinkElement>('link[rel="manifest"]');
  if (link)
    link.href = `/manifest.webmanifest?${new URLSearchParams({ launch: location.pathname + location.search })}`;
}
let updating = false;
let registration: ServiceWorkerRegistration | undefined;
let checkState: "idle" | "checking" | "checked" | "failed" = "idle";
let installFailed = false;
let preparationError = "";
let attemptWorker: ServiceWorker | null = null;
function failureText(error: unknown, stage: string) {
  return describeError({
    stage,
    name: error instanceof Error ? error.name : "Error",
    message: error instanceof Error ? error.message : String(error),
  });
}
const watched = new WeakSet<ServiceWorker>();
function watch(worker: ServiceWorker | null) {
  if (!worker || watched.has(worker)) return;
  watched.add(worker);
  attemptWorker = worker;
  let installed =
    worker.state === "installed" ||
    worker.state === "activating" ||
    worker.state === "activated";
  worker.addEventListener("statechange", () => {
    if (worker.state === "installed") installed = true;
    if (
      worker.state === "redundant" &&
      !installed &&
      worker === attemptWorker
    ) {
      installFailed = true;
      preparationError ||= "更新に失敗しました。詳細は取得できませんでした。";
    }
    if (worker.state === "installed" && worker === attemptWorker) {
      installFailed = false;
      preparationError = "";
    }
    void renderStatus();
  });
}
function observe(value: ServiceWorkerRegistration) {
  if (registration === value) return;
  registration = value;
  value.addEventListener("updatefound", () => {
    installFailed = false;
    preparationError = "";
    watch(value.installing);
    void renderStatus();
  });
  watch(value.installing);
}
let renderSequence = 0;
async function renderStatus() {
  const panel = document.querySelector<HTMLElement>("[data-pwa-status]");
  if (!panel) return;
  const sequence = ++renderSequence;
  const set = (key: string, text: string) => {
    const element = panel.querySelector(`[data-pwa-${key}]`);
    if (element) element.textContent = text;
  };
  set("mode", standalone() ? "PWA" : "通常ブラウザ");
  set("version", `${__APP_VERSION__} (${__DEPLOY_COMMIT__.slice(0, 7)})`);
  set("error", preparationError);
  if (!("serviceWorker" in navigator)) {
    set("next", "確認できません");
    set("storage", "この環境では利用できません");
    set("state", "更新確認は利用できません");
    return;
  }
  let current = registration;
  try {
    current ||= await navigator.serviceWorker.getRegistration("/");
  } catch (error) {
    set("error", failureText(error, "登録状態の確認"));
    set("storage", "保存状態を確認できません");
    set("state", "更新確認に失敗しました");
    return;
  }
  if (sequence !== renderSequence) return;
  if (current) observe(current);
  const waiting = current?.waiting;
  const installing = current?.installing;
  const active = navigator.serviceWorker.controller || current?.active;
  if (installing) {
    const storage = panel.querySelector("[data-pwa-storage]");
    if (!storage?.textContent?.startsWith("保存中")) set("storage", "保存中");
    set("state", active ? "新版を保存中" : "初回の保存中");
    set("next", "なし");
    const percent = await workerRequest<number | null>(
      installing,
      "PWA_PROGRESS",
      1500,
    ).catch(() => null);
    if (sequence !== renderSequence || !panel.isConnected) return;
    set(
      "storage",
      typeof percent === "number" ? `保存中（${percent}%）` : "保存中",
    );
    return;
  }
  let saved: ReleaseStatus | undefined;
  let next: ReleaseStatus | undefined;
  let statusError = "";
  await Promise.all([
    active
      ? workerRequest<ReleaseStatus>(active, "PWA_STATUS")
          .then((value) => {
            saved = value;
          })
          .catch((error) => {
            statusError = failureText(error, "状態取得");
          })
      : undefined,
    waiting
      ? workerRequest<ReleaseStatus>(waiting, "PWA_STATUS")
          .then((value) => {
            next = value;
          })
          .catch((error) => {
            statusError = failureText(error, "状態取得");
          })
      : undefined,
  ]);
  if (sequence !== renderSequence || !panel.isConnected) return;
  set("error", preparationError || statusError);
  set(
    "storage",
    installFailed
      ? "保存失敗（次回オンライン時に再試行）"
      : saved?.complete || next?.complete
        ? "保存済み"
        : saved?.complete === false
          ? "保存データが不足しています"
          : active
            ? "保存状態を確認できません"
            : "未準備",
  );
  set(
    "next",
    next
      ? `${next.appVersion || "版不明"} (${next.version.slice(0, 8)})`
      : waiting
        ? "確認できません"
        : "なし",
  );
  const ready = !!waiting && next?.complete === true;
  set(
    "state",
    ready
      ? "次回起動で反映予定"
      : waiting
        ? "新版の保存状態を確認できません"
        : installFailed
          ? "新版の保存に失敗しました"
          : statusError
            ? "更新処理の状態を確認できませんでした"
            : checkState === "checking"
              ? "確認中"
              : checkState === "failed"
                ? "更新確認に失敗しました"
                : !navigator.onLine
                  ? "オフラインのため確認できません"
                  : checkState === "checked"
                    ? "更新なし"
                    : standalone()
                      ? "未確認"
                      : "PWAから開くと更新を確認できます",
  );
}
async function updateOfflineAssets() {
  if (
    !standalone() ||
    !navigator.onLine ||
    !("serviceWorker" in navigator) ||
    updating
  )
    return;
  updating = true;
  checkState = "checking";
  if (!registration?.installing) {
    installFailed = false;
    preparationError = "";
  }
  void renderStatus();
  try {
    const current = await navigator.serviceWorker.register("/sw.js", {
      scope: "/",
      updateViaCache: "none",
    });
    observe(current);
    await current.update();
    checkState = "checked";
  } catch (error) {
    checkState = "failed";
    preparationError ||= failureText(error, "更新確認");
    // 通信・容量制限で準備できない場合は、次のオンライン起動で再試行する。
  } finally {
    updating = false;
    void renderStatus();
  }
}
document.addEventListener("astro:page-load", () => {
  updateManifest();
  void renderStatus();
  void updateOfflineAssets();
});
window.addEventListener("calculator:url-change", updateManifest);
window.addEventListener("popstate", updateManifest);
window.addEventListener("online", () => {
  void updateOfflineAssets();
});
// ClientRouterによらない初回アクセスにも対応。
updateManifest();
void updateOfflineAssets();

window.addEventListener("offline", () => {
  void renderStatus();
});
document.addEventListener("visibilitychange", () => {
  if (
    document.visibilityState === "visible" &&
    document.querySelector("[data-pwa-status]")
  ) {
    void renderStatus();
    void updateOfflineAssets();
  }
});
void renderStatus();

if ("serviceWorker" in navigator)
  navigator.serviceWorker.addEventListener("message", (event) => {
    if (
      event.origin !== location.origin ||
      event.source !== attemptWorker ||
      event.data?.type !== "PWA_FAILURE"
    )
      return;
    const detail = event.data.detail as ErrorDetail | undefined;
    if (
      !detail ||
      typeof detail.stage !== "string" ||
      typeof detail.name !== "string" ||
      typeof detail.message !== "string"
    )
      return;
    preparationError = describeError(detail);
    installFailed = true;
    void renderStatus();
  });

// 表示中のページだけで保存進捗を取得する。
setInterval(() => {
  if (
    document.querySelector("[data-pwa-status]") &&
    document.visibilityState === "visible" &&
    registration?.installing
  )
    void renderStatus();
}, 2000);
