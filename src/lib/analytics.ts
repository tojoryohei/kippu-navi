import {
  readEngineReload,
  type EngineReloadRecovery,
} from "@/lib/engine-reload-diagnostics";
import * as Sentry from "@sentry/browser";
import posthog from "posthog-js";
import type { EngineReadiness } from "@/lib/engine-client";
import {
  buildSearchCompletedProperties,
  buildSearchUrl,
  type SearchAnalyticsInput,
  type SearchOutcome,
  type SearchResultAnalytics,
} from "@/lib/analytics-events";
import {
  initializeGoogleAnalytics,
  trackGooglePageView,
} from "@/lib/google-analytics";
import {
  classifyCalculationError,
  isBusinessSearchError,
  SearchOperationError,
  type EngineCapability,
} from "@/lib/search-errors";
import { sentryDataCollection } from "@/lib/sentry-data-collection";
import { copyDiagnostics, exceptionDiagnostics } from "@/lib/error-diagnostics";
import {
  browserDiagnostics,
  initializeBrowserDiagnostics,
} from "@/lib/browser-diagnostics";
import type { SearchErrorDetails } from "@/lib/search-errors";

const posthogKey = import.meta.env.PUBLIC_POSTHOG_KEY;
const googleAnalyticsId = import.meta.env.PUBLIC_GOOGLE_ANALYTICS_ID;
const sentryDsn = import.meta.env.PUBLIC_SENTRY_DSN;
const POSTHOG_TOOLBAR_STORAGE_KEY = "_postHogToolbarParams";
let initialized = false;
const reportedFailures = new Set<string>();

function alreadyReported(details: SearchErrorDetails) {
  return Boolean(details.failureId && reportedFailures.has(details.failureId));
}
function rememberFailure(details: SearchErrorDetails) {
  if (!details.failureId) return;
  reportedFailures.add(details.failureId);
  if (reportedFailures.size > 100)
    reportedFailures.delete(reportedFailures.values().next().value!);
}

function releaseProperties() {
  return {
    engine_version: __WASM_VERSION__,
    app_version: __APP_VERSION__,
    deploy_commit: __DEPLOY_COMMIT__,
    environment: __DEPLOY_ENVIRONMENT__,
  };
}

function disablePostHogToolbar() {
  try {
    window.localStorage.removeItem(POSTHOG_TOOLBAR_STORAGE_KEY);
  } catch {
    // Storage may be unavailable in privacy-restricted browsers.
  }
}

function isKnownExternalError(event: Sentry.ErrorEvent) {
  const exceptions = event.exception?.values;
  if (exceptions?.length !== 1) return false;
  const { type, value, mechanism, stacktrace } = exceptions[0];
  if (mechanism?.handled !== false) return false;

  const frames = stacktrace?.frames ?? [];
  // 拡張機能のタブ宛て送信失敗にはスタックも拡張機能のURLも付かない。
  if (type === "Error") {
    return (
      value === "Invalid call to runtime.sendMessage(). Tab not found." &&
      mechanism.type === "auto.browser.global_handlers.onunhandledrejection" &&
      frames.length === 0
    );
  }

  // Sentryのフレームは古い順。末尾が例外の発生箇所。
  const source = frames[frames.length - 1];
  if (!source?.filename) return false;
  if (
    type === "ReferenceError" &&
    /^imobile_jsonp_callback_[0-9a-f]+ is not defined$/.test(value ?? "")
  ) {
    return (
      source.filename.split(/[?#]/, 1)[0] ===
      "https://spnativeapi-tls.i-mobile.co.jp/api/ad_spot.ashx"
    );
  }

  // ブラウザが挿入したスクリプトは表示中のページを発生元として報告する。
  // CONFIGやinitは一般的な名前なので、呼び出し元も照合する。
  const caller = frames[frames.length - 2];
  if (
    caller?.filename !== source.filename ||
    source.filename.split(/[?#]/, 1)[0] !==
      event.request?.url?.split(/[?#]/, 1)[0]
  )
    return false;

  switch (value) {
    case "Can't find variable: CONFIG":
      return (
        type === "ReferenceError" &&
        source.function === "updateGapFiller" &&
        caller.function === "updateFooterPositions"
      );
    case "Can't find variable: currentInset":
      return (
        type === "ReferenceError" &&
        source.function === "init" &&
        caller.function === "global code"
      );
    case "undefined is not an object (evaluating 'window.webkit.messageHandlers.scrollEventHandler.postMessage')":
      return (
        type === "TypeError" &&
        source.function === "sendScrollEvent" &&
        caller.function === "?"
      );
    default:
      return false;
  }
}

function initialize() {
  if (initialized || typeof window === "undefined") return;
  initialized = true;
  if (posthogKey) {
    disablePostHogToolbar();
    posthog.init(posthogKey, {
      api_host: "/ingest",
      ui_host: "https://us.posthog.com",
      // タブを閉じた後の再訪も同じブラウザとして集計する。
      persistence: "localStorage+cookie",
      cookie_expiration: 365,
      person_profiles: "never",
      // パス変更と検索実行によるクエリ変更をPVとして自動計測する。
      capture_pageview: { path: true, search: true },
      capture_pageleave: true,
      disable_session_recording: true,
      // 手動イベント計測を維持し、利用していないアンケートの取得を停止する。
      disable_surveys: true,
      autocapture: false,
      capture_performance: true,
      // posthog-js has no public disable_toolbar option; omit only the Toolbar extension.
      __extensionClasses: { toolbar: undefined },
    });
  }
  initializeGoogleAnalytics(googleAnalyticsId, window, document);
  if (sentryDsn) {
    initializeBrowserDiagnostics();
    Sentry.init({
      dsn: sentryDsn,
      tunnel: "/monitoring",
      environment: __DEPLOY_ENVIRONMENT__,
      release: `${__APP_VERSION__}+${__DEPLOY_COMMIT__}`,
      dataCollection: sentryDataCollection,
      sendClientReports: false,
      tracesSampleRate: 0,
      // 試行履歴内の元例外まで構造化contextを保持する。
      normalizeDepth: 10,
      // 新しい遷移が始まると、古いView TransitionのreadyがAbortErrorで拒否される。
      // アニメーションのスキップであり、アプリ障害ではない。
      ignoreErrors: [
        /Old view transition aborted by new view transition/,
        /View transition was skipped because document visibility state is hidden\.?/,
        /Transition was aborted because of invalid state\. Viewport size changed/,
        /Transition was skipped\. New ViewTransition started/,
        /Transition was skipped\. skipTransition\(\) called/,
        /Non-Error promise rejection captured with value: undefined/,
      ],
      integrations(defaultIntegrations) {
        return defaultIntegrations.filter(
          (integration) => integration.name !== "BrowserSession",
        );
      },
      beforeSend(event) {
        if (isKnownExternalError(event)) return null;
        const browser = browserDiagnostics();
        event.contexts = { ...event.contexts, browser_diagnostics: browser };
        event.tags = {
          ...event.tags,
          display_mode: browser.displayMode,
          service_worker_controlled: String(
            browser.serviceWorkerControlled ?? "unknown",
          ),
        };
        const exception = event.exception?.values?.[0];
        const navigation = browser.navigation as
          { completed?: boolean } | undefined;
        if (
          exception?.value ===
            "InvalidStateError: Transition was aborted because of invalid state. Document hidden" &&
          browser.visibility === "hidden" &&
          navigation?.completed === true
        )
          return null;
        const frames = exception?.stacktrace?.frames || [];
        // Sentry's browser-extension inbound filter is enabled. These
        // one-line inline-script events expose no extension URL in their frames.
        // The Firefox reader global is not referenced by the application.
        const isInjectedFirefoxReader =
          frames.length === 1 &&
          (exception?.value === "Can't find variable: __firefox__" ||
            exception?.value ===
              "undefined is not an object (evaluating 'window.__firefox__.reader')");
        if (isInjectedFirefoxReader) return null;
        // SymBrowser injects a global anchor modifier that is absent from the application.
        const isInjectedSymBrowser =
          frames.length === 1 &&
          frames[0].function === "global code" &&
          exception?.type === "ReferenceError" &&
          exception.value ===
            "Can't find variable: SymBrowser_ModifyAnchorTagWithTarget";
        if (isInjectedSymBrowser) return null;
        const fetchErrors = (event.breadcrumbs || []).filter(
          (breadcrumb) =>
            breadcrumb.category === "fetch" && breadcrumb.level === "error",
        );
        const isCancelledNavigationRejection =
          exception?.type === "UnhandledRejection" &&
          exception.value ===
            "Non-Error promise rejection captured with value: undefined" &&
          fetchErrors.length > 0;
        if (isCancelledNavigationRejection) return null;
        delete event.user;
        if (event.request) {
          delete event.request.cookies;
          delete event.request.headers;
          delete event.request.data;
        }
        return event;
      },
    });
  }
}

export const analytics = {
  capture(event: string, properties?: Record<string, unknown>) {
    initialize();
    const browser = browserDiagnostics();
    if (posthogKey)
      posthog.capture(event, {
        ...releaseProperties(),
        display_mode: browser.displayMode,
        service_worker_controlled: browser.serviceWorkerControlled,
        ...properties,
        $current_url: buildSearchUrl(window.location),
      });
  },
};

export function getCalculationErrorType(error: string) {
  const code = classifyCalculationError(error);
  return code === "calculation_failed" ? "calculation_error" : code;
}

export interface SearchEventContext {
  searchId: string;
  startedAt: number;
  capability: EngineCapability;
  searchType: string;
  calculationMode?: string;
  search: SearchAnalyticsInput;
  readiness?: EngineReadiness;
  requestId?: string;
  reloadRecovery?: EngineReloadRecovery;
  apiFailure?: SearchErrorDetails;
  localFallbackOutcome?: "started" | "success" | "failure";
}

export function createSearchId() {
  return typeof crypto !== "undefined" && "randomUUID" in crypto
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

export function normalizeSearchError(
  error: unknown,
  capability: EngineCapability,
): SearchOperationError {
  if (error instanceof SearchOperationError) return error;
  const exception = error instanceof Error ? error : new Error(String(error));
  return new SearchOperationError({
    message: exception.message,
    code: classifyCalculationError(exception.message),
    source: "client",
    stage: "calculation",
    exceptionName: exception.name,
    capability,
    retryable: false,
    retryCount: 0,
    workerRestartCount: 0,
    diagnostics: { exception: exceptionDiagnostics(error) },
  });
}

function attachErrorDiagnostics(
  scope: Sentry.Scope,
  details: SearchErrorDetails,
) {
  const { diagnostics, ...summary } = details;
  scope.setContext("search_error", {
    ...summary,
    message: summary.message.slice(0, 1_000),
  });
  if (diagnostics)
    scope.setContext("engine_diagnostics", { ...copyDiagnostics(diagnostics) });
  if (diagnostics?.workerPhase)
    scope.setTag("worker_phase", diagnostics.workerPhase);
  if (diagnostics?.workerBootstrapStage)
    scope.setTag("worker_bootstrap_stage", diagnostics.workerBootstrapStage);
  if (diagnostics?.workerPhase === "before_start") {
    const status = diagnostics.workerScriptProbe?.status;
    scope.setTag(
      "worker_script_probe",
      status === undefined ? "network_error" : String(status),
    );
  }
  const reload = readEngineReload();
  if (reload) scope.setContext("engine_reload", { ...reload });
  if (diagnostics?.recoveryFailureId)
    scope.setTag("recovery_failure_id", diagnostics.recoveryFailureId);
  if (details.failureId) scope.setTag("failure_id", details.failureId);
}

function completedSearchProperties(
  context: SearchEventContext,
  outcome: SearchOutcome,
  errorCode?: string,
  result?: SearchResultAnalytics,
) {
  if (context.search.searchUrl === buildSearchUrl(window.location)) {
    context.reloadRecovery ??= readEngineReload(true);
  }
  const reload = context.reloadRecovery;
  return {
    ...(reload
      ? {
          engine_reload: true,
          reload_failure_id: reload.failureId,
          reload_elapsed_ms: Date.now() - reload.startedAt,
          reload_outcome: outcome,
        }
      : {}),
    ...(context.readiness?.initialError?.failureId
      ? {
          recovery_failure_id: context.readiness.initialError.failureId,
          ...(context.readiness.initialError.diagnostics?.workerBootstrapRetried
            ? { worker_bootstrap_retried: true }
            : {}),
        }
      : {}),
    ...buildSearchCompletedProperties({
      searchType: context.searchType,
      calculationMode: context.calculationMode,
      capability: context.capability,
      elapsedMs: Math.round(performance.now() - context.startedAt),
      engineRecovered: Boolean(context.readiness?.recovered),
      retryCount: context.readiness?.retryCount || 0,
      workerRestartCount: context.readiness?.workerRestartCount || 0,
      outcome,
      errorCode,
      search: context.search,
      result,
    }),
    ...(context.apiFailure
      ? {
          api_fallback_outcome: context.localFallbackOutcome,
          api_error_code: context.apiFailure.code,
        }
      : {}),
  };
}

export function captureSearchError(
  error: unknown,
  context: SearchEventContext,
) {
  if (context.apiFailure) context.localFallbackOutcome = "failure";
  const normalized = normalizeSearchError(error, context.capability);
  const details = normalized.details;
  const businessError = isBusinessSearchError(details);
  analytics.capture("search_completed", {
    ...completedSearchProperties(
      context,
      businessError ? "business_error" : "system_error",
      details.code,
    ),
    retry_count: Math.max(
      details.retryCount,
      context.readiness?.retryCount || 0,
    ),
    worker_restart_count: Math.max(
      details.workerRestartCount,
      context.readiness?.workerRestartCount || 0,
    ),
    ...(details.diagnostics?.recoveryFailureId
      ? { recovery_failure_id: details.diagnostics.recoveryFailureId }
      : {}),
    ...(details.failureId ? { failure_id: details.failureId } : {}),
  });

  if (!businessError && !alreadyReported(details)) {
    initialize();
    if (sentryDsn) {
      Sentry.withScope((scope) => {
        attachErrorDiagnostics(scope, details);
        if (context.reloadRecovery)
          scope.setContext("engine_reload", { ...context.reloadRecovery });
        if (context.apiFailure)
          scope.setContext("api_fallback", {
            failure: {
              ...context.apiFailure,
              diagnostics: copyDiagnostics(context.apiFailure.diagnostics),
            },
            outcome: context.localFallbackOutcome,
          });
        if (context.readiness?.initialError)
          scope.setContext("engine_recovery", {
            ...context.readiness,
            diagnostics: copyDiagnostics(context.readiness.diagnostics),
          });
        scope.setTags({
          error_code: details.code,
          error_stage: details.stage,
          capability: details.capability || context.capability,
          http_status: details.httpStatus?.toString() || "none",
          retry_count: details.retryCount.toString(),
          worker_restart_count: details.workerRestartCount.toString(),
          app_version: __APP_VERSION__,
          engine_version: __WASM_VERSION__,
          deploy_commit: __DEPLOY_COMMIT__,
        });
        if (details.elapsedMs !== undefined)
          scope.setTag("elapsed_ms", details.elapsedMs.toString());
        if (context.requestId) scope.setTag("request_id", context.requestId);
        scope.setExtra("search_url", window.location.href);
        scope.setFingerprint([
          details.code,
          details.stage,
          details.capability || context.capability,
          String(details.httpStatus || "none"),
        ]);
        Sentry.captureException(normalized);
        rememberFailure(details);
      });
    }
  }
  return normalized;
}

export function captureEngineRecovery(
  readiness: EngineReadiness,
  context: SearchEventContext,
) {
  context.readiness = readiness;
}

export function captureSuccessfulSearch(
  context: SearchEventContext,
  result: SearchResultAnalytics,
) {
  if (context.apiFailure) context.localFallbackOutcome = "success";
  analytics.capture(
    "search_completed",
    completedSearchProperties(context, "success", undefined, result),
  );
}

export function captureUnhandledError(error: unknown, component: string) {
  if (
    error instanceof SearchOperationError &&
    error.details.code === "unsupported_environment"
  )
    return;
  initialize();
  if (!sentryDsn) return;
  if (error instanceof SearchOperationError && alreadyReported(error.details))
    return;
  Sentry.withScope((scope) => {
    if (error instanceof SearchOperationError) {
      attachErrorDiagnostics(scope, error.details);
      scope.setTags({
        error_code: error.details.code,
        error_stage: error.details.stage,
        capability: error.details.capability || "all",
        retry_count: String(error.details.retryCount),
        worker_restart_count: String(error.details.workerRestartCount),
      });
    } else
      scope.setContext("exception_diagnostics", {
        ...exceptionDiagnostics(error),
      });
    scope.setTag("component", component);
    scope.setTags(releaseProperties());
    Sentry.captureException(error);
    if (error instanceof SearchOperationError) rememberFailure(error.details);
  });
}

// ClientRouterの初回表示・遷移完了時にSDKを初期化し、GAのPVを送る。
// PostHogのPVはSDKが自動送信する。
export function trackPageView() {
  initialize();
  trackGooglePageView(googleAnalyticsId, window, document);
}
