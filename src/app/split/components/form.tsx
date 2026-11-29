import { useEngineState, useEngineReload } from "@/lib/use-engine-state";
import { createResourceDiagnostics } from "@/lib/resource-diagnostics";
import { exceptionDiagnostics } from "@/lib/error-diagnostics";
import { appendSplitResults } from "@/lib/append-split-results";
import { useState, useTransition, useEffect, useRef, useCallback } from "react";
import { useForm, Controller, type SubmitHandler, useWatch } from "react-hook-form";
import { RiArrowUpDownLine } from "react-icons/ri";
import SplitResults from "@/app/split/components/split-results";
import { replaceCalculatorUrl } from "@/lib/calculator-location";
import { navigatePreservingScroll } from "@/lib/navigation";
import { createEngineClient, type EngineClient } from "@/lib/engine-client";
import { captureEngineRecovery, captureSearchError, captureSuccessfulSearch, createSearchId, type SearchEventContext } from "@/lib/analytics";
import { buildSearchUrl } from "@/lib/analytics-events";
import { formatEngineError, classifyCalculationError, isRetryableEngineError, SearchOperationError } from "@/lib/search-errors";

import stationData from "@/app/split/data/station-data.json";
import SelectStation from "@/app/split/components/select-station";
import AdvancedOptions from "@/app/split/components/advanced-options";
import { API_REQUEST_TIMEOUT_MS, createAbortTimeout, fetchWithNetworkRetry, getApiUrl } from "@/app/lib/api";
import type {
    SearchOption,
    SearchType,
    SplitFareResult,
    Station,
    SplitFareSummary,
    SplitFareSegment,
    SplitFarePlan,
    SplitStationResponse,
    SplitCalculationResponse,
    SplitCalculationResult,
    SplitCalculationSegment,
} from "@/app/types";

let stationMap: Map<string, (typeof stationData)[number]> | undefined;

function getStationMap() {
    return stationMap ??= new Map(stationData.map(station => [station.name, station]));
}

interface ExtendedSplitFormInput {
    startStation: Station | null;
    endStation: Station | null;
    forbiddenStations: Station[];
    maxSplits: number;
    searchType: SearchType;
}

interface SplitFormProps {
    isPreview?: boolean;
    pathname: string;
    initialFrom?: string;
    initialTo?: string;
    initialSearchType?: string;
    initialForbiddenStations?: string[];
    initialMaxSplits?: number;
    result?: SplitFareResult | null;
    error?: string | null;
    serverTime?: number | null;
}

const SEARCH_TYPE_OPTIONS: SearchOption[] = [
    { value: "ticket", label: "乗車券" },
    { value: "pass1", label: "定期券１箇月" },
    { value: "pass3", label: "定期券３箇月" },
    { value: "pass6", label: "定期券６箇月" },
];

function adaptWasmResponseToSplitFareResult(wasmRes: SplitCalculationResponse): SplitFareResult {
    const normalSegs = wasmRes.normal?.segments || [];
    const normal: SplitFareSummary = {
        departureStation: normalSegs[0]?.path ? normalSegs[0].path[0] : (normalSegs[0]?.start || ""),
        arrivalStation: normalSegs[normalSegs.length - 1]?.path ? normalSegs[normalSegs.length - 1].path[normalSegs[normalSegs.length - 1].path.length - 1] : (normalSegs[normalSegs.length - 1]?.end || ""),
        totalEigyoKilo: normalSegs.reduce((sum: number, s: SplitCalculationSegment) => sum + (s.totalEigyoKilo || 0), 0),
        printedViaLines: normalSegs.flatMap((s: SplitCalculationSegment) => s.via || []),
        fare: wasmRes.normal?.totalAmount || 0,
    };

    const results: SplitFarePlan[] = (wasmRes.results || []).map((res: SplitCalculationResult) => {
        const segments: SplitFareSegment[] = (res.segments || []).map((seg: SplitCalculationSegment) => {
            const segFare = (seg.result?.Fare || 0) + (seg.result?.BarrierFreeFee || 0) + (seg.result?.Charge || 0);
            return {
                departureStation: seg.start,
                arrivalStation: seg.end,
                fare: {
                    departureStation: seg.path[0],
                    arrivalStation: seg.path[seg.path.length - 1],
                    totalEigyoKilo: seg.totalEigyoKilo || 0,
                    printedViaLines: seg.via || [],
                    fare: segFare,
                }
            };
        });

        return {
            id: JSON.stringify(res.segments.map(seg => [seg.start, seg.end, seg.path])),
            totalFare: res.totalAmount || 0,
            segments,
        };
    });

    return {
        normal,
        results,
    };
}

function validateSplitStationResponse(value: unknown, capability: "ticket" | "pass"): SplitStationResponse {
    if (!value || typeof value !== "object") {
        throw new SearchOperationError({ message: "経路データの形式が不正です。", code: "api_response_invalid", source: "api", stage: "api_response_validate", capability, exceptionName: "ValidationError", retryable: false, retryCount: 0, workerRestartCount: 0 });
    }
    const response = value as Partial<SplitStationResponse>;
    if (response.error) return response as SplitStationResponse;
    const paths = [response.normal, ...(Array.isArray(response.results) ? response.results : [])];
    const validShape = Array.isArray(response.normal) && Array.isArray(response.results) && paths.every(path => Array.isArray(path) && path.every(station => typeof station === "string"));
    const lengths = paths.filter(Array.isArray).map(path => path.length);
    const invalidPathCount = lengths.filter(length => length < 2).length;
    if (!validShape || invalidPathCount > 0) {
        throw new SearchOperationError({ message: "経路データの取得に失敗しました。", code: invalidPathCount > 0 ? "path_invalid" : "api_response_invalid", source: "api", stage: "api_response_validate", capability, exceptionName: "ValidationError", retryable: false, retryCount: 0, workerRestartCount: 0, pathCount: lengths.length, invalidPathCount, minimumPathLength: lengths.length ? Math.min(...lengths) : 0 });
    }
    return response as SplitStationResponse;
}

function createApiTimeoutError(capability: "ticket" | "pass") {
    return new SearchOperationError({
        message: `APIから${API_REQUEST_TIMEOUT_MS / 1000}秒以内に応答がありませんでした。しばらくしてから再試行してください。`,
        code: "api_timeout",
        source: "api",
        stage: "api_fetch",
        capability,
        exceptionName: "TimeoutError",
        retryable: true,
        retryCount: 0,
        workerRestartCount: 0,
        elapsedMs: API_REQUEST_TIMEOUT_MS,
    });
}

function createApiHttpError(status: number, capability: "ticket" | "pass") {
    return new SearchOperationError({ message: `経路APIがエラーを返しました (${status})`, code: "api_http_failed", source: "api", stage: "api_fetch", capability, exceptionName: "HttpError", httpStatus: status, retryable: status === 408 || status === 429 || status >= 500, retryCount: 0, workerRestartCount: 0 });
}

export default function SplitForm({
    isPreview = false,
    pathname,
    initialFrom,
    initialTo,
    initialSearchType,
    initialForbiddenStations,
    initialMaxSplits,
    result: initialResult,
    error: initialError,
    serverTime: initialServerTime,
}: SplitFormProps) {
    const [isPending, startTransition] = useTransition();

    const isIcPass = pathname === "/split/auto/ic-pass";
    const isPass = pathname === "/split/auto/pass";

    // ローカルでの計算結果・エラー・計測時間および検索タイプの管理State
    const [isCalculating, setIsCalculating] = useState(false);
    const [result, setResult] = useState<SplitFareResult | null>(initialResult || null);
    const [error, setError] = useState<string | null>(initialError || null);
    const [serverTime, setServerTime] = useState<number | null>(initialServerTime || null);
    const [searchedType, setSearchedType] = useState<SearchType>(
        (initialSearchType === "pass1" || initialSearchType === "pass3" || initialSearchType === "pass6")
            ? initialSearchType
            : (isIcPass || isPass ? "pass6" : "ticket")
    );
    // 期間ボタンの表示状態を管理するState（useWatchは未登録フィールドで不安定なため独立管理）
    const [selectedPeriod, setSelectedPeriod] = useState<SearchType>(
        (initialSearchType === "pass1" || initialSearchType === "pass3" || initialSearchType === "pass6")
            ? initialSearchType
            : (isIcPass || isPass ? "pass6" : "ticket")
    );

    const lastTrackedSearch = useRef<string>("");
    const searchContextRef = useRef<SearchEventContext | null>(null);
    const pendingErrorRef = useRef<unknown>(null);

    const workerRef = useRef<EngineClient | null>(null);
    const [engineClient, setEngineClient] = useState<EngineClient | null>(null);
    const { status: engineState, error: engineError } = useEngineState(engineClient, selectedPeriod === "ticket" ? "ticket" : "pass", true);
    const [isLocalPreparing, setIsLocalPreparing] = useState(false);

    // 最新の計算リクエストIDを追跡し、古い計算結果を破棄する
    const latestCalcIdRef = useRef<number>(0);
    const [resultSearchId, setResultSearchId] = useState(0);

    const defaultSearchType = (initialSearchType === "pass1" || initialSearchType === "pass3" || initialSearchType === "pass6")
        ? initialSearchType
        : (isIcPass || isPass ? "pass6" : "ticket");

    const { handleSubmit, control, formState: { isValid, errors }, getValues, setValue, trigger, clearErrors } = useForm<ExtendedSplitFormInput>({
        mode: "onChange",
        defaultValues: {
            startStation: null,
            endStation: null,
            forbiddenStations: [],
            maxSplits: isIcPass ? 1 : 0,
            searchType: defaultSearchType,
        },
    });

    // 種別・期間切り替え時は、入力済みの経路だけ再検証する。
    // 空フォームではNext.js版と同じくエラーを表示しない。
    const refreshValidationForTypeChange = useCallback(() => {
        const hasRouteInput = Boolean(getValues("startStation") || getValues("endStation"));
        if (hasRouteInput) {
            void trigger(["startStation", "endStation"]);
        } else {
            clearErrors(["startStation", "endStation"]);
        }
    }, [clearErrors, getValues, trigger]);

    const apiAbortRef = useRef<AbortController | null>(null);
    const localWorkerRef = useRef<EngineClient | null>(null);
    useEffect(() => () => {
        apiAbortRef.current?.abort("disposed");
        localWorkerRef.current?.terminate();
        localWorkerRef.current = null;
    }, []);

    const mountedRef = useRef(true);
    useEffect(() => {
        mountedRef.current = true;
        return () => { mountedRef.current = false; };
    }, []);

    const onSubmit: SubmitHandler<ExtendedSplitFormInput> = useCallback(async (data) => {
        if (!mountedRef.current) return;
        const state = workerRef.current?.getState(data.searchType === "ticket" ? "ticket" : "pass");
        if (!state || (state.status === "preparing" && !state.environmentSupported) || (state.status === "failed" && state.error.code !== "unsupported_environment" && !isRetryableEngineError(new SearchOperationError(state.error)))) return;

        const calcId = ++latestCalcIdRef.current;
        setResultSearchId(calcId);
        if (!data.startStation?.name || !data.endStation?.name) return;
        const shouldRestartEngine = (state.status === "failed" && state.error.code !== "unsupported_environment") || isRetryableEngineError(pendingErrorRef.current);

        apiAbortRef.current?.abort("superseded");
        const abort = new AbortController();
        apiAbortRef.current = abort;
        const stopLocalWorker = () => {
            localWorkerRef.current?.terminate();
            localWorkerRef.current = null;
        };
        stopLocalWorker();
        const calculationStartedAt = performance.now();
        const capability = data.searchType === "ticket" ? "ticket" : "pass";
        pendingErrorRef.current = null;
        setError(null);
        setResult(null);
        setServerTime(null);
        setIsCalculating(true);

        setIsLocalPreparing(false);
        if (shouldRestartEngine) workerRef.current?.restart();

        const newParams = new URLSearchParams();
        if (data.startStation.name) {
            newParams.set("from", data.startStation.name);
        }
        if (data.endStation.name) {
            newParams.set("to", data.endStation.name);
        }
        if (!isIcPass && data.maxSplits > 0) {
            newParams.set("maxSplits", String(data.maxSplits));
        }
        for (const station of data.forbiddenStations) {
            newParams.append("noSplitStation", station.name);
        }
        if (data.searchType && data.searchType !== "ticket") {
            const monthsMap: Record<string, string> = { pass1: "1", pass3: "3", pass6: "6" };
            const mVal = monthsMap[data.searchType] || "6";
            newParams.set("months", mVal);
        }
        new URLSearchParams(typeof window !== "undefined" ? window.location.search : "").forEach((val, key) => {
            if (key !== "from" && key !== "to" && key !== "month" && key !== "months" && key !== "searchType" && key !== "noSplitStation" && key !== "maxSplits") {
                newParams.set(key, val);
            }
        });

        const nextPath = pathname;
        const newUrl = `${nextPath}?${newParams.toString()}`;
        // URLバーだけ更新
        replaceCalculatorUrl(newUrl);

        const monthsMap: Partial<Record<SearchType, number>> = { pass1: 1, pass3: 3, pass6: 6 };
        const searchContext: SearchEventContext = {
            searchId: createSearchId(),
            startedAt: calculationStartedAt,
            capability,
            searchType: data.searchType,
            search: {
                searchSurface: "split",
                searchUrl: buildSearchUrl(window.location),
                originStation: data.startStation.name,
                destinationStation: data.endStation.name,
                routeStations: [data.startStation.name, data.endStation.name],
                months: monthsMap[data.searchType],
                maxSplits: data.maxSplits,
                noSplitStations: data.forbiddenStations.map(station => station.name),
                isIc: isIcPass,
            },
        };
        searchContextRef.current = searchContext;

        // 検索タイプの確定
        setSearchedType(data.searchType);

        const runLocally = async () => {
            if (abort.signal.aborted || !workerRef.current) return;
            // 通常検索は既存の共有Workerを維持し、重い端末内探索だけ終了可能なWorkerに分離する。
            const localWorker = createEngineClient({ isolated: true });
            localWorkerRef.current = localWorker;
            let receivedFirstResult = false;
            localWorker.onmessage = event => {
                if (abort.signal.aborted || calcId !== latestCalcIdRef.current) return;
                if (!receivedFirstResult && (event.data.type === "partial_result" || String(event.data.type).startsWith("success"))) {
                    receivedFirstResult = true;
                    setServerTime(performance.now() - calculationStartedAt);
                }
                workerRef.current?.onmessage?.(event);
                if (event.data.type === "error" || String(event.data.type).startsWith("success")) {
                    localWorker.terminate();
                    if (localWorkerRef.current === localWorker) localWorkerRef.current = null;
                }
            };
            setIsLocalPreparing(true);
            const readiness = await localWorker.ensureReady(capability);
            if (abort.signal.aborted || calcId !== latestCalcIdRef.current) return;
            setIsLocalPreparing(false);
            searchContext.readiness = readiness;
            localWorker.postMessage({
                type: capability === "ticket" ? "calculateOptimalSplitTicket" : "calculateOptimalSplitPass",
                payload: {
                    startStationName: data.startStation!.name, endStationName: data.endStation!.name,
                    maxSplits: data.maxSplits, noSplitStations: data.forbiddenStations.map(station => station.name),
                    months: monthsMap[data.searchType] || 1, isIc: isIcPass, requestId: calcId
                },
            });
        };
        const apiTimeout = createAbortTimeout(abort.signal);
        const apiDiagnostics = createResourceDiagnostics();
        try {
            await workerRef.current?.ensureEnvironmentSupported();
            if (abort.signal.aborted || calcId !== latestCalcIdRef.current) return;
            if (!navigator.onLine) { apiTimeout.dispose(); await runLocally(); return; }
            const monthsMap: Record<string, string> = { pass1: "1", pass3: "3", pass6: "6" };
            const query = new URLSearchParams({
                from: data.startStation.name,
                to: data.endStation.name,
            });
            if (data.searchType !== "ticket") {
                query.set("months", monthsMap[data.searchType] || "6");
            }
            if (!isIcPass && data.maxSplits > 0) {
                query.set("maxSplits", String(data.maxSplits));
            }
            for (const station of data.forbiddenStations) {
                query.append("noSplitStation", station.name);
            }
            let endpoint = "";
            if (data.searchType === "ticket") {
                endpoint = "/api/split/auto/ticket";
            } else if (isIcPass) {
                endpoint = "/api/split/auto/ic-pass";
            } else {
                endpoint = "/api/split/auto/pass";
            }
            let apiRes: Response;
            try {
                apiRes = await fetchWithNetworkRetry(`${getApiUrl(endpoint)}?${query.toString()}`, { signal: apiTimeout.signal }, apiDiagnostics);
            } catch (fetchError) {
                if (apiTimeout.didTimeout()) throw createApiTimeoutError(capability);
                throw new SearchOperationError({ message: fetchError instanceof Error ? fetchError.message : String(fetchError), code: "api_network_failed", source: "api", stage: "api_fetch", capability, exceptionName: fetchError instanceof Error ? fetchError.name : "Error", retryable: true, retryCount: 0, workerRestartCount: 0 });
            }
            if (apiTimeout.didTimeout()) throw createApiTimeoutError(capability);
            searchContext.requestId = apiRes.headers.get("X-Request-ID") || undefined;
            if (apiRes.status === 408 || apiRes.status === 429 || apiRes.status >= 500) {
                throw createApiHttpError(apiRes.status, capability);
            }
            let rawResponse: unknown;
            try {
                rawResponse = await apiDiagnostics.measure(apiRes.url || endpoint, "api_response_parse", 1, () => apiRes.json(), {
                    status: () => apiRes.status, timedOut: () => apiTimeout.didTimeout(),
                });
            } catch (parseError) {
                if (apiTimeout.didTimeout()) throw createApiTimeoutError(capability);
                if (!apiRes.ok) throw createApiHttpError(apiRes.status, capability);
                throw new SearchOperationError({ message: "経路APIの応答を解析できませんでした。", code: "api_response_invalid", source: "api", stage: "api_response_parse", capability, exceptionName: parseError instanceof Error ? parseError.name : "SyntaxError", retryable: false, retryCount: 0, workerRestartCount: 0 });
            }
            if (apiTimeout.didTimeout()) throw createApiTimeoutError(capability);
            const res = validateSplitStationResponse(rawResponse, capability);
            apiTimeout.dispose();
            if (!apiRes.ok && !res.error) {
                throw createApiHttpError(apiRes.status, capability);
            }
            if (abort.signal.aborted) return;
            setServerTime(performance.now() - calculationStartedAt);
            if (res.error) {
                pendingErrorRef.current = new SearchOperationError({ message: res.error, code: classifyCalculationError(res.error, apiRes.status), source: "api", stage: "calculation", capability, exceptionName: "ApiCalculationError", httpStatus: apiRes.status, retryable: false, retryCount: 0, workerRestartCount: 0 });
                setError(res.error);
                setIsCalculating(false);
            } else {
                if (!workerRef.current) return;
                const readiness = await workerRef.current.ensureReady(capability);
                searchContext.readiness = readiness;
                captureEngineRecovery(readiness, searchContext);

                const monthsMap: Record<string, number> = { pass1: 1, pass3: 3, pass6: 6 };
                const months = monthsMap[data.searchType] || 1;

                const splitPaths = (res.results && res.results.length > 0)
                    ? res.results
                    : [res.normal];

                if (abort.signal.aborted) return;
                workerRef.current.postMessage({
                    type: "calculate",
                    payload: {
                        splitPaths,
                        months,
                        isIc: isIcPass,
                        isTicket: data.searchType === "ticket",
                        requestId: calcId,
                    }
                });
            }
        } catch (err: unknown) {
            const snapshot = apiDiagnostics.snapshot();
            if (err instanceof SearchOperationError && err.details.source === "api") {
                const fetches = snapshot.resources?.filter(resource => resource.phase === "api_fetch") || [];
                err.details.retryCount = Math.max(0, fetches.length - 1);
                err.details.diagnostics = {
                    ...snapshot, exception: snapshot.resources?.slice().reverse().find(resource => resource.exception)?.exception || exceptionDiagnostics(err),
                    abortReason: apiTimeout.didTimeout() ? "timeout" : abort.signal.aborted ? (abort.signal.reason === "disposed" ? "disposed" : "superseded") : undefined
                };
            }
            apiTimeout.dispose();
            if (abort.signal.aborted) return;
            const details = err instanceof SearchOperationError ? err.details : null;
            if (details && (details.code === "api_network_failed" || details.code === "api_timeout" ||
                (details.code === "api_http_failed" && (details.httpStatus === 408 || details.httpStatus === 429 || (details.httpStatus || 0) >= 500)))) {
                searchContext.apiFailure = details;
                searchContext.localFallbackOutcome = "started";
                try { await runLocally(); return; } catch (localError) {
                    searchContext.localFallbackOutcome = "failure";
                    err = localError;
                }
            }
            if (abort.signal.aborted) return;
            stopLocalWorker();
            pendingErrorRef.current = err;
            setIsLocalPreparing(false);

            setError(formatEngineError(err));
            setIsCalculating(false);
        }
    }, [pathname, isIcPass]);

    useEffect(() => {
        if (isPreview || typeof window === "undefined") return;

        const initWorker = () => {
            if (workerRef.current) {
                workerRef.current.terminate();
                workerRef.current = null;
            }

            const worker = createEngineClient();
            workerRef.current = worker;
            setEngineClient(worker);

            worker.onmessage = (e) => {
                const { type, result, error, requestId, details } = e.data;
                if (requestId !== undefined && requestId !== latestCalcIdRef.current) return;
                if (type === "partial_result") {
                    setResult(current => appendSplitResults(current, adaptWasmResponseToSplitFareResult(result)));
                } else if (type === "success" || type === "success_calculate_optimal_split_ticket") {
                    // 最新のリクエストIDと一致する場合のみ結果を反映（古い計算結果を破棄）
                    if (requestId === latestCalcIdRef.current && !result.streamed) {
                        const adaptedResult = adaptWasmResponseToSplitFareResult(result);
                        setResult(adaptedResult);
                    }
                    setIsCalculating(false);

                } else if (type === "error") {
                    pendingErrorRef.current = details ? new SearchOperationError(details) : new Error(error);
                    setError(error);
                    setIsCalculating(false);
                }
            };
        };

        initWorker();

        return () => {
            if (workerRef.current) {
                workerRef.current.terminate();
                workerRef.current = null;
            }
        };
    }, [isPreview]);

    const initialAutoExecutedRef = useRef(false);
    const autoSearchCancelledRef = useRef(false);
    const initialForbiddenStationsKey = initialForbiddenStations?.join("\u0000") ?? "";

    useEffect(() => {
        const fromVal = initialFrom ?? null;
        const toVal = initialTo ?? null;

        const startStation = fromVal ? getStationMap().get(fromVal) || { name: fromVal, kana: "" } : null;
        const endStation = toVal ? getStationMap().get(toVal) || { name: toVal, kana: "" } : null;

        let currentSearchType: SearchType = (isIcPass || isPass ? "pass6" : "ticket");
        if (initialSearchType === "pass1" || initialSearchType === "pass3" || initialSearchType === "pass6") {
            currentSearchType = initialSearchType;
        }

        setValue("startStation", startStation);
        setValue("endStation", endStation);
        const forbiddenNames = initialForbiddenStationsKey
            ? initialForbiddenStationsKey.split("\u0000")
            : [];
        const forbiddenStations = forbiddenNames
            .map(name => getStationMap().get(name))
            .filter(station => station !== undefined);
        const selectedMaxSplits = initialMaxSplits ?? (isIcPass ? 1 : 0);
        setValue("forbiddenStations", forbiddenStations);
        setValue("maxSplits", selectedMaxSplits);
        setValue("searchType", currentSearchType);
        setTimeout(() => { setSelectedPeriod(currentSearchType); }, 0);

        if (!fromVal && !toVal) {
            setTimeout(() => {
                setResult(null);
                setError(null);
                setServerTime(null);
            }, 0);
        } else if (startStation && endStation && !initialAutoExecutedRef.current) {
            initialAutoExecutedRef.current = true;
            setTimeout(() => {
                trigger(["startStation", "endStation"]).then((valid) => {
                    if (valid) {
                        const snapshot = JSON.stringify(getValues());
                        void workerRef.current?.ensureEnvironmentSupported().then(() => {
                            if (!mountedRef.current || autoSearchCancelledRef.current || JSON.stringify(getValues()) !== snapshot) return;
                            return onSubmit({
                                startStation,
                                endStation,
                                forbiddenStations,
                                maxSplits: selectedMaxSplits,
                                searchType: currentSearchType,
                            });
                        }).catch(() => { /* 準備失敗は状態購読で表示する。 */ });
                    }
                });
            }, 50);
        } else if (startStation || endStation) {
            setTimeout(() => {
                trigger(["startStation", "endStation"]);
            }, 0);
        }
    }, [initialFrom, initialTo, initialSearchType, initialForbiddenStationsKey, initialMaxSplits, isIcPass, isPass, setValue, trigger, onSubmit, getValues]);

    // 検索完了の匿名集計と障害通知（計算結果またはエラーが返ってきたタイミングで実行）
    useEffect(() => {
        if (typeof window === "undefined" || isCalculating) return;

        const currentFrom = getValues("startStation")?.name;
        const currentTo = getValues("endStation")?.name;
        const currentSearchType = getValues("searchType") || "ticket";
        const currentMaxSplits = getValues("maxSplits");
        const currentForbiddenStations = getValues("forbiddenStations") ?? [];
        const noSplitStations = currentForbiddenStations.map(station => station.name);

        if (currentFrom && currentTo) {
            const context = searchContextRef.current;
            const currentSearchKey = context?.searchId || JSON.stringify([currentFrom, currentTo, currentSearchType, currentMaxSplits, noSplitStations]);

            // 同じ検索条件での重複送信を防止
            if (lastTrackedSearch.current !== currentSearchKey) {
                // 1. 正常に計算結果が返ってきた場合
                if (result && !error) {
                    const runTracking = () => {
                        if (!context) return;
                        const best = result.results.reduce<SplitFarePlan | undefined>(
                            (currentBest, candidate) => !currentBest || candidate.totalFare < currentBest.totalFare ? candidate : currentBest,
                            undefined,
                        );
                        captureSuccessfulSearch(context, {
                            normalFareYen: result.normal.fare,
                            ...(best ? {
                                bestFareYen: best.totalFare,
                                savingsYen: Math.max(result.normal.fare - best.totalFare, 0),
                                bestSplitCount: Math.max(best.segments.length - 1, 0),
                            } : {}),
                            candidateCount: result.results.length,
                        });
                    };

                    if (typeof window.requestIdleCallback === "function") {
                        window.requestIdleCallback(runTracking);
                    } else {
                        setTimeout(runTracking, 50);
                    }

                    lastTrackedSearch.current = currentSearchKey;
                }
                // 2. エラーが返ってきた場合
                else if (error) {
                    const runTrackingError = () => {
                        if (context) captureSearchError(pendingErrorRef.current || new Error(error), context);
                    };

                    if (typeof window.requestIdleCallback === "function") {
                        window.requestIdleCallback(runTrackingError);
                    } else {
                        setTimeout(runTrackingError, 50);
                    }

                    lastTrackedSearch.current = currentSearchKey;
                }
            }
        }
    }, [result, error, isCalculating, getValues]);

    const baseLabel = SEARCH_TYPE_OPTIONS.find(
        o => o.value === searchedType
    )?.label || "運賃";
    const searchedTypeLabel = (searchedType !== "ticket" && isIcPass) ? `IC${baseLabel}` : baseLabel;

    const startStationVal = useWatch({ control, name: "startStation" });
    const endStationVal = useWatch({ control, name: "endStation" });
    const currentType = useWatch({ control, name: "searchType" }) ?? selectedPeriod;
    const forbiddenStations = useWatch({ control, name: "forbiddenStations" }) ?? [];
    const maxSplits = useWatch({ control, name: "maxSplits" }) ?? (isIcPass ? 1 : 0);

    const canSwap = !!startStationVal || !!endStationVal;
    const isPeriodDisabled = pathname === "/split/auto/ticket";

    // 駅名が変更された際に、相互のバリデーションを再評価する
    useEffect(() => {
        if (startStationVal?.name || endStationVal?.name) {
            trigger(["startStation", "endStation"]);
        }
    }, [startStationVal?.name, endStationVal?.name, trigger]);

    const handleSwapStations = () => {
        const currentStart = getValues("startStation");
        const currentEnd = getValues("endStation");
        setValue("startStation", currentEnd, { shouldValidate: true });
        setValue("endStation", currentStart, { shouldValidate: true });
    };

    const validateStation = (value: Station | null, fieldName: "startStation" | "endStation") => {
        if (!value || !value.name) return false;
        const stations = getStationMap();
        const currentStationData = stations.get(value.name);
        if (!currentStationData) return "正しい駅名を選択または入力してください";

        const startVal = getValues("startStation");
        const endVal = getValues("endStation");
        if (startVal?.name && endVal?.name && startVal.name === endVal.name) {
            return "乗車駅と降車駅には異なる駅を指定してください";
        }

        // IC定期券の時のエリアバリデーション
        if (isIcPass) {
            if (!currentStationData.icPassAreaName) {
                return "この駅はIC定期券エリア外のため、IC定期券の計算はできません";
            }

            if (fieldName === "startStation" && endVal?.name) {
                const partnerStationData = stations.get(endVal.name);
                if (partnerStationData?.icPassAreaName && currentStationData.icPassAreaName !== partnerStationData.icPassAreaName) {
                    return `エリアを跨ぐ計算はできません（${currentStationData.name}駅は${currentStationData.icPassAreaName}です）`;
                }
            } else if (fieldName === "endStation" && startVal?.name) {
                const partnerStationData = stations.get(startVal.name);
                if (partnerStationData?.icPassAreaName && currentStationData.icPassAreaName !== partnerStationData.icPassAreaName) {
                    return `エリアを跨ぐ計算はできません（${currentStationData.name}駅は${currentStationData.icPassAreaName}です）`;
                }
            }
        }

        return true;
    };

    const handleTabChange = (tab: "ticket" | "pass" | "ic-pass") => {
        setResult(null);
        setError(null);
        setServerTime(null);

        let nextPath = "/split/auto/ticket";
        let nextSearchType: SearchType = "ticket";

        if (tab === "pass") {
            nextSearchType = (selectedPeriod === "pass1" || selectedPeriod === "pass3" || selectedPeriod === "pass6")
                ? selectedPeriod
                : "pass6";
            nextPath = "/split/auto/pass";
        } else if (tab === "ic-pass") {
            nextSearchType = (selectedPeriod === "pass1" || selectedPeriod === "pass3" || selectedPeriod === "pass6")
                ? selectedPeriod
                : "pass6";
            nextPath = "/split/auto/ic-pass";
        }

        if (tab === "ic-pass" && maxSplits !== 1) {
            setValue("maxSplits", 1);
        } else if (isIcPass && tab !== "ic-pass") {
            // IC定期券専用の固定上限を他の券種へ引き継がない。
            setValue("maxSplits", 0);
        }
        setSelectedPeriod(nextSearchType);
        updateUrlAndState(nextPath, nextSearchType);
    };

    const handlePeriodChange = (period: "pass1" | "pass3" | "pass6") => {
        setSelectedPeriod(period);
        setValue("searchType", period);
        refreshValidationForTypeChange();
        setResult(null);
        setError(null);
        setServerTime(null);
    };

    const updateUrlAndState = (nextPath: string, nextSearchType: SearchType) => {
        setValue("searchType", nextSearchType);
        refreshValidationForTypeChange();

        const startStation = getValues("startStation");
        const endStation = getValues("endStation");
        const currentForbiddenStations = getValues("forbiddenStations") ?? [];
        const currentMaxSplits = getValues("maxSplits") ?? (nextPath === "/split/auto/ic-pass" ? 1 : 0);

        // クエリパラメータをマージ (from, to, months の順に並び替え)
        const newParams = new URLSearchParams();
        if (startStation?.name) {
            newParams.set("from", startStation.name);
        }
        if (endStation?.name) {
            newParams.set("to", endStation.name);
        }
        if (nextSearchType !== "ticket") {
            const monthsMap: Record<string, string> = { pass1: "1", pass3: "3", pass6: "6" };
            const mVal = monthsMap[nextSearchType] || "6";
            newParams.set("months", mVal);
        }
        if (nextPath !== "/split/auto/ic-pass" && currentMaxSplits > 0) {
            newParams.set("maxSplits", String(currentMaxSplits));
        }
        for (const station of currentForbiddenStations) {
            newParams.append("noSplitStation", station.name);
        }
        new URLSearchParams(typeof window !== "undefined" ? window.location.search : "").forEach((val, key) => {
            if (key !== "from" && key !== "to" && key !== "month" && key !== "months" && key !== "searchType" && key !== "noSplitStation" && key !== "maxSplits") {
                newParams.set(key, val);
            }
        });

        const queryString = newParams.toString();
        const newUrl = queryString ? `${nextPath}?${queryString}` : nextPath;

        // パスが変わる場合のみ Astroでルーティング遷移
        if (nextPath !== pathname) {
            startTransition(() => {
                navigatePreservingScroll(newUrl);
            });
        } else {
            // 同じページ内ならURLバーだけ更新
            replaceCalculatorUrl(newUrl);
        }
    };

    useEngineReload(engineError, () => updateUrlAndState(pathname, getValues("searchType")));

    return (
        <main className="max-w-2xl mx-auto w-full">
            {/* 第1階層: 目的選択タブ */}
            <div className="grid grid-cols-3 gap-1.5 p-1 bg-slate-100 rounded-xl mb-4">
                <button
                    type="button"
                    onClick={() => handleTabChange("ticket")}
                    className={`py-2 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all cursor-pointer text-center ${!isIcPass && !isPass
                        ? "bg-white text-blue-600 shadow-sm font-bold"
                        : "text-slate-600 hover:text-slate-900 hover:bg-white/50"
                        }`}
                >
                    {"乗車券"}
                </button>
                <button
                    type="button"
                    onClick={() => handleTabChange("pass")}
                    className={`py-2 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all cursor-pointer text-center ${isPass
                        ? "bg-white text-blue-600 shadow-sm font-bold"
                        : "text-slate-600 hover:text-slate-900 hover:bg-white/50"
                        }`}
                >
                    {"定期券"}
                </button>
                <button
                    type="button"
                    onClick={() => handleTabChange("ic-pass")}
                    className={`py-2 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all cursor-pointer text-center ${isIcPass
                        ? "bg-white text-blue-600 shadow-sm font-bold"
                        : "text-slate-600 hover:text-slate-900 hover:bg-white/50"
                        }`}
                >
                    {"IC定期券"}
                </button>
            </div>

            {/* 第2階層: 期間選択トグル */}
            <div className="h-11 mb-6">
                <div className="grid grid-cols-3 gap-1.5 p-1 bg-slate-50 border border-slate-200 rounded-xl">
                    <button
                        type="button"
                        onClick={() => handlePeriodChange("pass1")}
                        disabled={isPeriodDisabled}
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && selectedPeriod === "pass1"
                            ? "bg-white text-blue-600 shadow-sm font-bold cursor-pointer"
                            : isPeriodDisabled
                                ? "text-slate-400 cursor-not-allowed opacity-50"
                                : "text-slate-500 hover:text-slate-800 hover:bg-white/30 cursor-pointer"
                            }`}
                    >
                        {"1箇月"}
                    </button>
                    <button
                        type="button"
                        onClick={() => handlePeriodChange("pass3")}
                        disabled={isPeriodDisabled}
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && selectedPeriod === "pass3"
                            ? "bg-white text-blue-600 shadow-sm font-bold cursor-pointer"
                            : isPeriodDisabled
                                ? "text-slate-400 cursor-not-allowed opacity-50"
                                : "text-slate-500 hover:text-slate-800 hover:bg-white/30 cursor-pointer"
                            }`}
                    >
                        {"3箇月"}
                    </button>
                    <button
                        type="button"
                        onClick={() => handlePeriodChange("pass6")}
                        disabled={isPeriodDisabled}
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && selectedPeriod === "pass6"
                            ? "bg-white text-blue-600 shadow-sm font-bold cursor-pointer"
                            : isPeriodDisabled
                                ? "text-slate-400 cursor-not-allowed opacity-50"
                                : "text-slate-500 hover:text-slate-800 hover:bg-white/30 cursor-pointer"
                            }`}
                    >
                        {"6箇月"}
                    </button>
                </div>
            </div>

            <form
                onChangeCapture={() => { autoSearchCancelledRef.current = true; }}
                onClickCapture={event => {
                    if ((event.target as HTMLElement).closest('button[type="button"]')) autoSearchCancelledRef.current = true;
                }}
                onSubmit={event => { void handleSubmit(onSubmit)(event); }}
                className="w-full"
            >
                <div className="flex flex-col gap-3 w-full">

                    <div className="flex flex-col w-full">
                        <div className="flex items-center gap-5 w-full">
                            <label htmlFor="start-station-split" className="w-12 shrink-0 whitespace-nowrap">乗車駅</label>
                            <div className="flex-1 w-full min-w-0">
                                <Controller
                                    name="startStation"
                                    control={control}
                                    rules={{ validate: (v) => validateStation(v, "startStation") }}
                                    render={({ field }) => (
                                        <SelectStation
                                            instanceId="start-station-split"
                                            {...field}
                                            options={stationData}
                                        />
                                    )}
                                />
                            </div>
                        </div>
                        <div className="min-h-8 ml-17">
                            {errors.startStation && (
                                <p className="text-red-500 text-xs">
                                    {errors.startStation.message}
                                </p>
                            )}
                        </div>
                    </div>

                    <div className="flex justify-center w-full -my-3 relative z-0 mb-4">
                        <button
                            type="button"
                            onClick={handleSwapStations}
                            disabled={!canSwap || isPending}
                            className="p-2 bg-white border border-gray-300 rounded-full shadow-sm text-gray-600 hover:bg-gray-100 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
                            aria-label="乗車駅と降車駅を入れ替える"
                            title="駅を入れ替える"
                        >
                            <RiArrowUpDownLine className="text-xl" />
                        </button>
                    </div>

                    <div className="flex flex-col w-full">
                        <div className="flex items-center gap-5 w-full">
                            <label htmlFor="end-station-split" className="w-12 shrink-0 whitespace-nowrap">降車駅</label>
                            <div className="flex-1 w-full min-w-0">
                                <Controller
                                    name="endStation"
                                    control={control}
                                    rules={{ validate: (v) => validateStation(v, "endStation") }}
                                    render={({ field }) => (
                                        <SelectStation
                                            instanceId="end-station-split"
                                            {...field}
                                            options={stationData}
                                        />
                                    )}
                                />
                            </div>
                        </div>
                        <div className="min-h-8 ml-17">
                            {errors.endStation && (
                                <p className="text-red-500 text-xs">
                                    {errors.endStation.message}
                                </p>
                            )}
                        </div>
                    </div>

                    <AdvancedOptions
                        isIcPass={isIcPass}
                        maxSplits={maxSplits}
                        onMaxSplitsChange={(value) => setValue("maxSplits", value)}
                        stations={forbiddenStations.filter((station) =>
                            station.name !== startStationVal?.name && station.name !== endStationVal?.name
                        )}
                        options={(stationData as Station[]).filter((station) =>
                            station.name !== startStationVal?.name && station.name !== endStationVal?.name
                        )}
                        onStationsChange={(value) => setValue("forbiddenStations", value)}
                    />

                    <div className="w-full">
                        <button
                            type="submit"
                            className="w-full px-6 py-3 bg-blue-500 text-white rounded disabled:bg-gray-400 hover:bg-blue-600 transition-colors cursor-pointer disabled:cursor-not-allowed"
                            disabled={!isValid || isCalculating || engineState === "preparing" || engineState === "failed"}
                        >
                            {engineState === "preparing" || isLocalPreparing
                                ? "計算エンジンを準備中"
                                : isCalculating
                                    ? "計算中"
                                    : `${isIcPass ? "IC" : ""}${SEARCH_TYPE_OPTIONS.find(o => o.value === currentType)?.label || "運賃"}を計算`
                            }
                        </button>
                    </div>
                </div>
            </form>

            <div className="my-8">
                <p className="min-h-4 text-right text-xs text-gray-400">
                    {serverTime != null ? `計算時間: ${serverTime}ms` : null}
                </p>
                {isCalculating && !result && <p className="py-5 border-t text-center text-gray-500">計算中です...</p>}
                {!isCalculating && (error || engineError) && (
                    <div className="py-5 border-t text-center text-red-500">
                        <p>{error || (engineError && formatEngineError(new SearchOperationError(engineError)))}</p>
                    </div>
                )}

                {result && (
                    <SplitResults key={resultSearchId} incomplete={Boolean(error)} onRetry={() => void handleSubmit(onSubmit)()} result={result} searchedTypeLabel={searchedTypeLabel} />
                )}
            </div>
            <div className="mt-8 pt-6 border-t border-gray-200 text-sm text-gray-500">
                <h2 className="font-bold text-gray-600 mb-2">💡 当システムについて</h2>
                <p className="mb-4 leading-relaxed">
                    {isIcPass ? (
                        "乗車駅と降車駅を入力するだけで、分割IC定期券の最安解を自動計算するツールです。経路は自動探索します。IC定期券（Kitaca・Suica・ICOCAエリア）に対応しています。1枚のICカードに情報を書き込めるように最大分割数は1回に制限しています。"
                    ) : isPass ? (
                        "乗車駅と降車駅を入力するだけで、分割定期券の最安解を自動計算するツールです。経路は自動探索します。"
                    ) : (
                        "乗車駅と降車駅を入力するだけで、分割乗車券の最安解を自動計算するツールです。経路は自動探索します。"
                    )}
                </p>

                <h2 className="font-bold text-gray-600 mb-2">ご利用手順</h2>
                <ol className="list-decimal list-inside space-y-1 ml-1">
                    <li>
                        <strong>種類の選択：</strong>
                        {isIcPass ? (
                            "「IC定期券」タブにて、定期の期間(1/3/6箇月)を選択してください。"
                        ) : isPass ? (
                            "「定期券」タブにて、定期の期間(1/3/6箇月)を選択してください。"
                        ) : (
                            "「乗車券」タブにて、運賃の計算が可能です。"
                        )}
                    </li>
                    <li><strong>駅の入力:</strong> 「乗車駅」と「降車駅」に駅名を入力し、候補から選択します。</li>
                    <li><strong>駅の入れ替え:</strong> 検索フォームの入力を逆にしたい場合は ⇅ ボタンを押すことで切り替わります。</li>
                    <li><strong>最安分割運賃の計算:</strong> 計算ボタンを押すと、自動で最安分割運賃とそれぞれのきっぷ情報が出力されます。</li>
                </ol>
            </div>
        </main >
    );
}
