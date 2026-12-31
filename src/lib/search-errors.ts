export type EngineCapability = "ticket" | "pass";

export type SearchErrorCode =
  | "engine_asset_fetch_failed"
  | "engine_initialization_failed"
  | "engine_initialization_timeout"
  | "worker_creation_failed"
  | "worker_runtime_failed"
  | "wasm_runtime_failed"
  | "wasm_instantiation_failed"
  | "graph_initialization_failed"
  | "api_timeout"
  | "api_network_failed"
  | "api_http_failed"
  | "api_response_invalid"
  | "path_invalid"
  | "calculation_failed"
  | "communication_retry_required"
  | "duplicate_route"
  | "fare_unregistered"
  | "extension_search_limit"
  | "unsupported_environment"
  | "unknown";

const DUPLICATE_ROUTE_ERROR = "経路が重複しています。";
const SAME_STATION_ERROR = "乗車駅と降車駅が同じです";
const ROUTE_TOO_LONG_ERROR =
  "途中駅を含む駅数が上限の2999駅を超えています。経路を短くしてください。";
const INVALID_REQUEST_INTERVAL_ERROR = "再考：要求区間誤り";
export const DISABILITY_DISCOUNT_PRIVATE_LINE_ERROR =
  "会社線を含む経路の身体障害者割引には対応していません。";
const UNREGISTERED_FARE_ERROR = "運賃が未登録です:";
const UNREGISTERED_PASS_FARE_ERROR = "私鉄定期運賃が見つかりません:";
const EXTENSION_SEARCH_LIMIT_ERROR =
  "延長経路の探索量が上限を超えました。通常モードで計算するか経路を指定し直してください";
const INVALID_EDGE_ERROR =
  "指定された経路に直接つながっていない駅があります。経路を確認してください。";
const PATH_NOT_FOUND_ERROR = "経路が見つかりませんでした";
const DISCONNECTED_ROUTE_ERROR =
  "指定された駅間はJR在来線のみで繋がっていません。経路入力検索を利用してください。";
const COMMUNICATION_RETRY_MESSAGE =
  "通信環境を確認して、もう一度計算してください。";

export function normalizeCalculationError(message: string): string {
  return message === PATH_NOT_FOUND_ERROR ? DISCONNECTED_ROUTE_ERROR : message;
}

export function classifyCalculationError(
  message: string,
  httpStatus?: number,
): SearchErrorCode {
  if (httpStatus === 422) return "path_invalid";
  if (message === COMMUNICATION_RETRY_MESSAGE)
    return "communication_retry_required";
  if (message === DUPLICATE_ROUTE_ERROR) return "duplicate_route";
  if (message === EXTENSION_SEARCH_LIMIT_ERROR) return "extension_search_limit";
  if (
    message === SAME_STATION_ERROR ||
    message === ROUTE_TOO_LONG_ERROR ||
    message === INVALID_REQUEST_INTERVAL_ERROR ||
    message === DISABILITY_DISCOUNT_PRIVATE_LINE_ERROR ||
    message === INVALID_EDGE_ERROR
  )
    return "path_invalid";
  if (message === PATH_NOT_FOUND_ERROR || message === DISCONNECTED_ROUTE_ERROR)
    return "path_invalid";
  if (
    message.includes(UNREGISTERED_FARE_ERROR) ||
    message.startsWith(UNREGISTERED_PASS_FARE_ERROR)
  )
    return "fare_unregistered";
  return "calculation_failed";
}

export type SearchErrorStage =
  | "api_fetch"
  | "api_response_parse"
  | "api_response_validate"
  | "worker_create"
  | "worker_bootstrap"
  | "wasm_runtime"
  | "wasm_fetch"
  | "wasm_instantiate"
  | "pass_graph_fetch"
  | "pass_graph_initialize"
  | "ticket_graph_fetch"
  | "ticket_graph_initialize"
  | "calculation"
  | "calculation_result_parse";

export interface ExceptionDiagnostics {
  message?: string;
  name?: string;
  stack?: string;
  filename?: string;
  line?: number;
  column?: number;
}

export interface EngineAssetResponse {
  serviceWorkerSource?: string;
  contentEncoding?: string;
  url?: string;
  status: number;
  cfRay?: string;
  cacheStatus?: string;
  contentLength?: number;
}

export interface ResourceAttempt {
  url: string;
  phase: string;
  attempt: number;
  elapsedMs: number;
  status?: number;
  timedOut?: boolean;
  receivedBytes?: number;
  abortReason?: "network_idle";
  response?: EngineAssetResponse;
  lastReceivedAgoMs?: number;
  outcome: "success" | "failure";
  exception?: ExceptionDiagnostics;
  fallbackFrom?: string;
}

export interface SearchDiagnostics {
  recoveryFailureId?: string;
  goRuntime?: { exitCode?: number; stderr: string };
  workerBootstrapStage?:
    | "environment_import"
    | "environment_check"
    | "module_import"
    | "sentry_initialize"
    | "engine_initialize"
    | "module_ready";
  moduleResources?: Array<{
    url: string;
    initiatorType: string;
    durationMs: number;
    transferSize: number;
    encodedBodySize: number;
    status?: number;
  }>;
  serviceWorker?: {
    controller: string;
    version?: string;
    appVersion?: string;
    exception?: ExceptionDiagnostics;
  };
  workerScriptProbe?: {
    status?: number;
    contentType?: string;
    contentLength?: number;
    redirected?: boolean;
    elapsedMs: number;
    exception?: ExceptionDiagnostics;
  };
  workerBootstrapRetried?: boolean;
  workerPhase?: "before_start" | "initializing" | "after_ready";
  workerElapsedMs?: number;
  workerReadyCapabilities?: EngineCapability[];
  receivedBytes?: number;
  resourceUrl?: string;
  exception?: ExceptionDiagnostics;
  workerUrl?: string;
  workerLocation?: string;
  generation?: number;
  phases?: Record<
    string,
    { phase: string; state: "started" | "completed"; elapsedMs: number }
  >;
  resources?: ResourceAttempt[];
  attempts?: Array<{
    code: SearchErrorCode;
    stage: SearchErrorStage;
    diagnostics?: SearchDiagnostics;
  }>;
  recoverySuppressed?: "active_requests";
  abortReason?: "timeout" | "superseded" | "disposed" | "aborted";
}

export interface SearchErrorDetails {
  failureId?: string;
  message: string;
  code: SearchErrorCode;
  source: "client" | "worker" | "wasm" | "api";
  stage: SearchErrorStage;
  exceptionName?: string;
  httpStatus?: number;
  capability?: EngineCapability;
  recoveryAction?: "reload";
  retryable: boolean;
  retryCount: number;
  workerRestartCount: number;
  elapsedMs?: number;
  pathCount?: number;
  invalidPathCount?: number;
  minimumPathLength?: number;
  diagnostics?: SearchDiagnostics;
}

const BUSINESS_ERROR_CODES = new Set<SearchErrorCode>([
  "unsupported_environment",
  "duplicate_route",
  "path_invalid",
  "fare_unregistered",
  "extension_search_limit",
  "communication_retry_required",
]);

export function isBusinessSearchError(details: SearchErrorDetails): boolean {
  return (
    BUSINESS_ERROR_CODES.has(details.code) ||
    (details.code === "api_http_failed" && details.httpStatus === 429)
  );
}

export class SearchOperationError extends Error {
  readonly details: SearchErrorDetails;

  constructor(details: SearchErrorDetails) {
    super(details.message);
    this.name = details.exceptionName || "SearchOperationError";
    this.details = details;
  }
}

const ENGINE_RECOVERY_STAGES = new Set<SearchErrorStage>([
  "wasm_runtime",
  "worker_create",
  "worker_bootstrap",
  "wasm_fetch",
  "wasm_instantiate",
  "pass_graph_fetch",
  "pass_graph_initialize",
  "ticket_graph_fetch",
  "ticket_graph_initialize",
]);

export function isRetryableEngineError(
  error: unknown,
): error is SearchOperationError {
  return (
    error instanceof SearchOperationError &&
    error.details.retryable &&
    ENGINE_RECOVERY_STAGES.has(error.details.stage)
  );
}

/** 通信関連の読み込み失敗には、利用者が取れる操作を案内する。 */
export function formatEngineError(error: unknown): string {
  if (!(error instanceof SearchOperationError))
    return error instanceof Error ? error.message : String(error);
  const details = error.details;
  if (details.code === "wasm_runtime_failed") return details.message;
  if (details.recoveryAction === "reload")
    return "計算に必要なファイルが見つかりません。ページを再読み込みしてからご利用ください。";
  if (
    details.code === "engine_asset_fetch_failed" ||
    details.code === "worker_runtime_failed" ||
    details.diagnostics?.resources?.some(
      (resource) => resource.abortReason === "network_idle",
    )
  ) {
    return COMMUNICATION_RETRY_MESSAGE;
  }
  if (isRetryableEngineError(error))
    return "計算エンジンを準備できませんでした。もう一度計算してください。";
  return details.message;
}
