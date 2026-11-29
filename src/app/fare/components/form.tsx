import { useEngineState, useEngineReload } from "@/lib/use-engine-state";
import TicketPricingOptions from "@/app/fare/components/ticket-pricing-options";
import RouteDistanceTable from "./route-distance-table";
import { ticketDiscounts, normalizeTicketPricing, type PassengerType, type DiscountId } from "@/app/fare/lib/ticket-pricing";
import CalculationProgress, { type RouteCalculationProgress } from "@/app/split/components/calculation-progress";
import RouteSplitOptions from "@/app/split/components/route-split-options";
import SplitResults from "@/app/split/components/split-results";
import type { SplitFareResult } from "@/app/types";
import { useForm, Controller, type SubmitHandler, useFieldArray, useWatch } from "react-hook-form";
import { useState, useRef, useEffect, useCallback } from "react";
import { RiArrowDownSLine, RiArrowUpDownLine } from "react-icons/ri";
import { ImArrowRight } from "react-icons/im";
import { captureEngineRecovery, captureSearchError, captureSuccessfulSearch, createSearchId, type SearchEventContext } from "@/lib/analytics";
import { buildSearchUrl } from "@/lib/analytics-events";
import { formatEngineError, isRetryableEngineError, SearchOperationError } from "@/lib/search-errors";

import stationData from "@/app/fare/data/stations.json";
import lineData from "@/app/fare/data/lines.json";
import { getLineByName, getKana, isPrivateRailwayLine, isShinkansen } from '@/app/fare/lib/load-data';
import SelectStation from "@/app/fare/components/select-station";
import SelectLine from "@/app/fare/components/select-line";

import { replaceCalculatorUrl } from "@/lib/calculator-location";
import { navigatePreservingScroll } from "@/lib/navigation";
import { createEngineClient, type EngineClient } from "@/lib/engine-client";
import { stringifyRoute, parseRoute } from "@/app/fare/lib/route-parser";

import type { Station, Line, TicketFareResult, PassFareResult, TicketFareResponse, IFormInput, PathStep, CalculationMode, SearchType } from "@/app/types";

let stationMap: Map<string, Station> | undefined;

function getStationMap(): Map<string, Station> {
    return stationMap ??= new Map(stationData.map(station => [station.name, station]));
}

interface FormValues extends IFormInput {
    departureSingleStation: boolean;
    arrivalSingleStation: boolean;
    passengerType: PassengerType;
    discountId: DiscountId;
    maxSplits: number;
    noSplitStations: string[];
    calculationMode: CalculationMode;
    searchType: SearchType;
}

interface FormProps {
    initialDepartureSingleStation?: boolean;
    initialArrivalSingleStation?: boolean;
    initialPassengerType?: PassengerType;
    initialDiscountId?: DiscountId;
    isPreview?: boolean;
    initialMaxSplits?: number;
    initialNoSplitStations?: string[];
    pathname: string;
    initialRoute?: string;
    initialFrom?: string;
    initialTo?: string;
    initialSearchType?: SearchType;
    initialCalculationMode?: CalculationMode;
}

const createApiRequestBody = (data: FormValues) => {
    if (data.startStation == null) {
        return null;
    }

    if (data.searchType !== "ticket") {
        for (const seg of data.segments) {
            if (seg.viaLine?.name) {
                if (isShinkansen(seg.viaLine.name)) {
                    return null;
                }
                if (isPrivateRailwayLine(seg.viaLine.name)) {
                    return null;
                }
            }
        }
    }

    const path: PathStep[] = [];

    path.push({
        stationName: data.startStation.name,
        lineName: data.segments[0]?.viaLine?.name ?? null,
    });

    data.segments.forEach((segment, index) => {
        if (segment.destinationStation) {
            const nextLine = data.segments[index + 1]?.viaLine?.name ?? null;
            path.push({
                stationName: segment.destinationStation.name,
                lineName: nextLine
            });
        }
    });

    const fullPath: PathStep[] = [];

    for (let i = 0; i < path.length - 1; i++) {
        const startStep = path[i];
        const endStep = path[i + 1];
        const lineName = startStep.lineName;
        if (!lineName) return null;
        const line = getLineByName(lineName);
        if (!line || !line.stations) return null;
        const stationsOnLine = line.stations;
        const startIdx = stationsOnLine.indexOf(startStep.stationName);
        const endIdx = stationsOnLine.indexOf(endStep.stationName);
        if (startIdx === -1 || endIdx === -1) return null;
        let segmentStations: string[];
        if (startIdx < endIdx) {
            segmentStations = stationsOnLine.slice(startIdx, endIdx);
        } else {
            segmentStations = stationsOnLine.slice(endIdx + 1, startIdx + 1).reverse();
        }
        for (const stationName of segmentStations) {
            fullPath.push({ stationName: stationName, lineName: lineName });
        }
    }

    fullPath.push(path[path.length - 1]);

    for (let i = 0; i < fullPath.length - 1; i++) {
        fullPath[i].lineName = getKana(fullPath[i].lineName!, fullPath[i].stationName, fullPath[i + 1].stationName);
    }

    return {
        fullPath,
        calculationMode: data.calculationMode,
        searchType: data.searchType
    };
};

export default function Form({
    isPreview = false,
    initialPassengerType = "adult",
    initialDepartureSingleStation = false,
    initialArrivalSingleStation = false,
    initialDiscountId = "none",
    initialRoute,
    initialMaxSplits = 0,
    initialNoSplitStations = [],
    pathname,
    initialFrom,
    initialTo,
    initialSearchType,
    initialCalculationMode = "normal",
}: FormProps) {
    const isRouteSplit = (pathname === "/split/route/ticket" || pathname === "/split/route/pass");
    const [splitResult, setSplitResult] = useState<SplitFareResult | null>(null);
    const lastTrackedSearch = useRef<string | null>(null);
    const searchContextRef = useRef<SearchEventContext | null>(null);
    const pendingErrorRef = useRef<unknown>(null);

    const { register, handleSubmit, control, setValue, getValues, trigger, clearErrors, formState: { isValid } } = useForm<FormValues>({
        mode: 'onChange',
        defaultValues: {
            ...normalizeTicketPricing(initialPassengerType, initialDiscountId),
            departureSingleStation: initialDepartureSingleStation,
            arrivalSingleStation: initialArrivalSingleStation,
            maxSplits: initialMaxSplits,
            noSplitStations: initialNoSplitStations,
            startStation: null,
            segments: [{ viaLine: null, destinationStation: null }],
            calculationMode: "normal",
            searchType: "ticket",
        },
    });

    const { fields, append, replace } = useFieldArray({ control, name: "segments" });

    const formValues = useWatch({ control }) as FormValues;

    // React state hooks defined before workerRef / useEffect to satisfy ESLint variable declaration order
    const [result, setResult] = useState<TicketFareResult | null>(null);
    const [serverTime, setServerTime] = useState<number | null>(null);
    const [isLoading, setIsLoading] = useState(false);
    const calculationBusyRef = useRef(false);
    const [progress, setProgress] = useState<RouteCalculationProgress>({ phase: "preparing", completed: 0, total: 0 });
    const [error, setError] = useState<string | null>(null);

    const workerRef = useRef<EngineClient | null>(null);
    const [engineClient, setEngineClient] = useState<EngineClient | null>(null);
    const { status: engineState, error: engineError } = useEngineState(engineClient, formValues.searchType === "ticket" ? "ticket" : "pass");

    const latestCalcIdRef = useRef<number>(0);
    const [resultSearchId, setResultSearchId] = useState(0);
    const isPassPage = (pathname === "/fare/pass" || pathname === "/split/route/pass");
    const defaultSearchType = initialSearchType || (isPassPage ? "pass6" : "ticket");
    const [selectedPeriod, setSelectedPeriod] = useState<SearchType>(defaultSearchType);

    const [resultPass, setResultPass] = useState<PassFareResult | null>(null);
    const [correctedStartPass, setCorrectedStartPass] = useState<string>("");
    const [correctedEndPass, setCorrectedEndPass] = useState<string>("");

    // 種別・期間切り替え時は、入力済みの経路だけ再検証する。
    // 空フォームではNext.js版と同じくエラーを表示しない。
    const refreshValidationForTypeChange = useCallback(() => {
        const currentStart = getValues("startStation");
        const currentSegments = getValues("segments") ?? [];
        const hasRouteInput = Boolean(currentStart) || currentSegments.some(
            (segment) => Boolean(segment.viaLine || segment.destinationStation),
        );

        if (hasRouteInput) {
            void trigger();
        } else {
            clearErrors();
        }
    }, [clearErrors, getValues, trigger]);

    const updateUrlAndState = useCallback((nextPath: string, nextSearchType: SearchType, overrideNoSplitStations?: string[]) => {
        setValue("searchType", nextSearchType);
        refreshValidationForTypeChange();

        const currentStart = getValues("startStation");
        const currentSegs = getValues("segments");

        const routeStr = stringifyRoute(currentStart, currentSegs);
        const newParams = new URLSearchParams();

        if (routeStr) {
            newParams.set("route", routeStr);
        }

        const calcMode = getValues("calculationMode") || initialCalculationMode || "normal";
        if (calcMode !== "normal") newParams.set("mode", calcMode);

        if (nextPath === "/fare/ticket" || nextPath === "/split/route/ticket") {
            const pricing = normalizeTicketPricing(getValues("passengerType"), getValues("discountId"));
            if (pricing.passengerType !== "adult") newParams.set("passengerType", pricing.passengerType);
            if (pricing.discountId !== "none") newParams.set("discountId", pricing.discountId);
        }
        if (nextPath === "/fare/ticket") {
            if (getValues("departureSingleStation")) newParams.set("departureSingleStation", "true");
            if (getValues("arrivalSingleStation")) newParams.set("arrivalSingleStation", "true");
        }

        if (nextSearchType !== "ticket") {
            const monthsMap: Record<string, string> = { pass1: "1", pass3: "3", pass6: "6" };
            const mVal = monthsMap[nextSearchType] || "6";
            newParams.set("months", mVal);
        }

        if (isRouteSplit) {
            const limit = getValues("maxSplits") || 0;
            if (limit > 0) newParams.set("maxSplits", String(limit));
            const noSplitStations = overrideNoSplitStations ?? getValues("noSplitStations") ?? [];
            for (const name of noSplitStations) newParams.append("noSplitStation", name);
        }
        const queryString = newParams.toString();
        const newUrl = queryString ? `${nextPath}?${queryString}` : nextPath;

        if (nextPath !== pathname) {
            navigatePreservingScroll(newUrl);
        } else {
            replaceCalculatorUrl(newUrl);
        }
    }, [setValue, getValues, initialCalculationMode, pathname, refreshValidationForTypeChange, isRouteSplit]);

    useEngineReload(engineError, () => updateUrlAndState(pathname, getValues("searchType")));

    const mountedRef = useRef(true);
    useEffect(() => {
        mountedRef.current = true;
        return () => { mountedRef.current = false; };
    }, []);

    const clearTicketResult = () => {
        ++latestCalcIdRef.current;
        if (isLoading) workerRef.current?.restart();
        setIsLoading(false);
        calculationBusyRef.current = false;
        setResult(null);
        setSplitResult(null);
        setServerTime(null);
        setError(null);
        updateUrlAndState(pathname, "ticket");
    };

    const changePricing = (passenger: string, discount: string) => {
        const pricing = normalizeTicketPricing(passenger, discount);
        setValue("passengerType", pricing.passengerType);
        setValue("discountId", pricing.discountId);
        clearTicketResult();
    };

    const onSubmit: SubmitHandler<FormValues> = useCallback(async (data) => {
        if (!mountedRef.current) return;
        const state = workerRef.current?.getState(data.searchType === "ticket" ? "ticket" : "pass");
        if (!state || state.status === "preparing" || (state.status === "failed" && state.error.code !== "unsupported_environment" && !isRetryableEngineError(new SearchOperationError(state.error)))) return;

        const calcId = ++latestCalcIdRef.current;
        setResultSearchId(calcId);
        const shouldRestartEngine = (state.status === "failed" && state.error.code !== "unsupported_environment") || calculationBusyRef.current || isRetryableEngineError(pendingErrorRef.current);
        pendingErrorRef.current = null;
        setProgress({ phase: "preparing", completed: 0, total: 0 });
        calculationBusyRef.current = true;
        setIsLoading(true);
        setError(null);

        setResult(null);
        setSplitResult(null);
        setResultPass(null);
        setCorrectedStartPass("");
        setCorrectedEndPass("");
        setServerTime(null);

        // 検索実行時に URL にクエリパラメータ route / months を付与・更新
        // data.noSplitStations を明示的に渡すことで、RouteSplitOptions の useEffect が
        // setValue した後でも getValues が古い値を返す競合状態を回避する。
        updateUrlAndState(pathname, data.searchType, data.noSplitStations ?? []);

        const routeStations = [
            data.startStation?.name,
            ...data.segments.map(segment => segment.destinationStation?.name),
        ].filter((station): station is string => Boolean(station));
        const routeLines = data.segments
            .map(segment => segment.viaLine?.name)
            .filter((line): line is string => Boolean(line));
        const monthsMap: Partial<Record<SearchType, number>> = { pass1: 1, pass3: 3, pass6: 6 };
        const searchContext: SearchEventContext = {
            searchId: createSearchId(),
            startedAt: performance.now(),
            capability: data.searchType === "ticket" ? "ticket" : "pass",
            searchType: data.searchType,
            calculationMode: data.calculationMode,
            search: {
                searchSurface: isRouteSplit ? "split" : "fare",
                searchUrl: buildSearchUrl(window.location),
                originStation: data.startStation?.name ?? "",
                destinationStation: routeStations[routeStations.length - 1] ?? "",
                routeStations,
                routeLines,
                months: monthsMap[data.searchType],
            },
        };
        searchContextRef.current = searchContext;

        const apiRequestBody = createApiRequestBody(data);

        if (!apiRequestBody) {
            const operationError = new SearchOperationError({ message: "経路が不完全です。", code: "path_invalid", source: "client", stage: "api_response_validate", capability: searchContext.capability, exceptionName: "ValidationError", retryable: false, retryCount: 0, workerRestartCount: 0 });
            pendingErrorRef.current = operationError;
            setError(operationError.message);
            setIsLoading(false);
            calculationBusyRef.current = false;
            return;
        }

        if (apiRequestBody.fullPath.length < 2) {
            const operationError = new SearchOperationError({ message: "不正な経路です", code: "path_invalid", source: "client", stage: "api_response_validate", capability: searchContext.capability, exceptionName: "ValidationError", retryable: false, retryCount: 0, workerRestartCount: 0, pathCount: 1, invalidPathCount: 1, minimumPathLength: apiRequestBody.fullPath.length });
            pendingErrorRef.current = operationError;
            setError(operationError.message);
            setIsLoading(false);
            calculationBusyRef.current = false;
            return;
        }

        if (!workerRef.current) return;
        try {
            if (shouldRestartEngine) workerRef.current.restart();
            await workerRef.current.ensureEnvironmentSupported();
            if (!mountedRef.current || calcId !== latestCalcIdRef.current) return;
            const readiness = await workerRef.current.ensureReady(searchContext.capability);
            searchContext.readiness = readiness;
            captureEngineRecovery(readiness, searchContext);
        } catch (readinessError) {
            if (!mountedRef.current || calcId !== latestCalcIdRef.current) return;
            pendingErrorRef.current = readinessError;

            setError(formatEngineError(readinessError));
            setIsLoading(false);
            calculationBusyRef.current = false;
            return;
        }

        if (data.searchType !== "ticket") {

            if (!mountedRef.current || calcId !== latestCalcIdRef.current) return;
            const stationNames = apiRequestBody.fullPath.map(p => p.stationName);

            const monthsMap: Record<string, number> = { pass1: 1, pass3: 3, pass6: 6 };
            const months = monthsMap[data.searchType] || 1;

            workerRef.current.postMessage({
                type: isRouteSplit ? "calculateRouteSplitPass" : "calculateRoutePass",
                payload: {
                    stationNames,
                    calculationMode: data.calculationMode,
                    maxSplits: data.maxSplits,
                    noSplitStations: data.noSplitStations || [],
                    months,
                    isIc: false,
                    requestId: calcId
                }
            });
            return;
        }

        if (data.searchType === "ticket") {
            if (!mountedRef.current || calcId !== latestCalcIdRef.current) return;
            workerRef.current.postMessage({
                type: isRouteSplit ? "calculateRouteSplitTicket" : "calculateRouteTicket",
                payload: {
                    fullPath: apiRequestBody.fullPath,
                    ...normalizeTicketPricing(data.passengerType, data.discountId),
                    ...(pathname === "/fare/ticket" ? {
                        departureSingleStation: data.departureSingleStation,
                        arrivalSingleStation: data.arrivalSingleStation,
                    } : {}),
                    calculationMode: data.calculationMode,
                    maxSplits: data.maxSplits,
                    noSplitStations: data.noSplitStations || [],
                    requestId: calcId
                }
            });
            return;
        }
    }, [pathname, updateUrlAndState, isRouteSplit]);

    useEffect(() => {
        if (isPreview || typeof window === "undefined") return;

        const initWorker = () => {
            if (workerRef.current) {
                workerRef.current.terminate();
                workerRef.current = null;
            }

            const worker = createEngineClient({ isolated: pathname === "/fare/ticket" });
            workerRef.current = worker;
            setEngineClient(worker);

            worker.onmessage = (e) => {
                const { type, result: wResult, error: wError, requestId, details } = e.data;
                if (requestId !== undefined && requestId !== latestCalcIdRef.current) return;
                if (type === "progress") {
                    if (requestId === latestCalcIdRef.current) setProgress(e.data as RouteCalculationProgress);

                } else if (type === "success_route_pass") {
                    if (requestId === latestCalcIdRef.current) {
                        setResultPass(wResult as PassFareResult);
                        if (wResult.correctedPath) {
                            setCorrectedStartPass(wResult.correctedPath[0] || "");
                            setCorrectedEndPass(wResult.correctedPath[wResult.correctedPath.length - 1] || "");
                        }
                    }
                    setIsLoading(false);
                    calculationBusyRef.current = false;

                } else if ((type === "success_route_split_ticket" || type === "success_route_split_pass")) {
                    setSplitResult(wResult.data as SplitFareResult);
                    setServerTime(wResult.time);
                    setIsLoading(false);
                    calculationBusyRef.current = false;
                } else if (type === "success_route_ticket") {
                    if (requestId === latestCalcIdRef.current) {
                        const ticketResult = wResult as TicketFareResponse;
                        setResult(ticketResult.data);
                        setServerTime(ticketResult.time);
                    }
                    setIsLoading(false);
                    calculationBusyRef.current = false;

                } else if (type === "error") {
                    pendingErrorRef.current = details ? new SearchOperationError(details) : new Error(wError);
                    setError(wError);
                    setIsLoading(false);
                    calculationBusyRef.current = false;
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
    }, [isPreview, pathname]);

    const initialAutoExecutedRef = useRef(false);
    const autoSearchCancelledRef = useRef(false);

    // 初期ルート/パラメータによるフォーム状態の復元
    // エンジン起動時には再実行しない。操作開始後の入力を初期値で上書きしないため。
    useEffect(() => {
        const routeParam = initialRoute;
        const fromParam = initialFrom;
        const toParam = initialTo;
        const modeParam = initialCalculationMode;

        let currentSearchType: SearchType = initialSearchType || (isPassPage ? "pass6" : "ticket");

        let startStation: Station | null = null;
        let initialSegments: { viaLine: Line | null; destinationStation: Station | null }[] = [{ viaLine: null, destinationStation: null }];

        if (routeParam) {
            const parsed = parseRoute(routeParam, stationData as Station[], lineData as Line[]);
            if (parsed?.startStation) {
                startStation = parsed.startStation;
                if (parsed.segments.length > 0) {
                    initialSegments = parsed.segments;
                }
            }
        } else {
            if (fromParam) {
                const matchedFrom = getStationMap().get(fromParam);
                if (matchedFrom) startStation = matchedFrom;
            }
            if (toParam) {
                const matchedTo = getStationMap().get(toParam);
                if (matchedTo) {
                    initialSegments = [{ viaLine: null, destinationStation: matchedTo }];
                }
            }
        }

        if (startStation) {
            setValue("startStation", startStation);
        } else {
            setValue("startStation", null as unknown as Station);
        }

        if (initialSegments.length > 0 && (initialSegments[0].viaLine !== null || initialSegments[0].destinationStation !== null)) {
            replace(initialSegments);
        } else {
            replace([{ viaLine: null, destinationStation: null }]);
            setTimeout(() => {
                setResult(null);
                setSplitResult(null);
                setResultPass(null);
                setError(null);
                setServerTime(null);
            }, 0);
        }

        setValue("searchType", currentSearchType);
        setTimeout(() => { setSelectedPeriod(currentSearchType); }, 0);

        if (modeParam && ["normal", "cheapest", "uncorrect"].includes(modeParam)) {
            setValue("calculationMode", modeParam);
        } else if (initialCalculationMode) {
            setValue("calculationMode", initialCalculationMode);
        }
        // URLから復元した状態も、入力途中・不正な駅名を含めて再検証する。
        // ここを完全な経路のときだけにすると、モード切り替え後の再生成で
        // React Hook Form のエラーが失われる。
        if (startStation || initialSegments.some(segment => segment.viaLine || segment.destinationStation)) {
            setTimeout(() => {
                void trigger();
            }, 100);
        }
        if (startStation && initialSegments[0].destinationStation) {
            if (!initialAutoExecutedRef.current) {
                initialAutoExecutedRef.current = true;
                const snapshot = JSON.stringify(getValues());
                void workerRef.current?.ensureReady(currentSearchType === "ticket" ? "ticket" : "pass").then(() => {
                    if (mountedRef.current && !autoSearchCancelledRef.current && JSON.stringify(getValues()) === snapshot) void handleSubmit(onSubmit)();
                }).catch(() => { /* 準備失敗は状態購読で表示する。 */ });
            }
        }
    }, [pathname, isPassPage, initialRoute, initialFrom, initialTo, initialSearchType, initialCalculationMode, replace, setValue, trigger, handleSubmit, onSubmit, getValues]);

    // 検索完了の匿名集計と障害通知（計算結果またはエラーが返ってきたタイミングで実行）
    useEffect(() => {
        if (typeof window === "undefined" || isLoading) return;

        const startStation = getValues("startStation");
        const segments = getValues("segments");
        const currentSearchType = getValues("searchType") || "ticket";
        const currentFrom = startStation?.name;
        const lastSegment = segments?.[segments.length - 1];
        const currentTo = lastSegment?.destinationStation?.name;

        if (currentFrom && currentTo) {
            // 経路文字列を生成
            const route = stringifyRoute(startStation, segments || []);
            const context = searchContextRef.current;
            const currentSearchKey = context?.searchId || `${route}_${currentSearchType}`;

            // 同じ検索条件での重複送信を防止
            if (lastTrackedSearch.current !== currentSearchKey) {
                // 1. 乗車券の計算結果が返ってきた場合
                if (splitResult && !error) {
                    const best = splitResult.results[0];
                    if (context) captureSuccessfulSearch(context, {
                        normalFareYen: splitResult.normal.fare,
                        bestFareYen: best?.totalFare,
                        savingsYen: best ? splitResult.normal.fare - best.totalFare : undefined,
                        bestSplitCount: best?.segments.length,
                        candidateCount: splitResult.results.length,
                    });
                    lastTrackedSearch.current = currentSearchKey;
                } else if (result) {
                    const runTracking = () => {
                        if (context) captureSuccessfulSearch(context, {
                            totalFareYen: result.fare,
                            distanceKm: result.totalEigyoKilo / 10,
                        });
                    };

                    if (typeof window.requestIdleCallback === "function") {
                        window.requestIdleCallback(runTracking);
                    } else {
                        setTimeout(runTracking, 50);
                    }

                    lastTrackedSearch.current = currentSearchKey;
                }
                // 2. 定期券の計算結果が返ってきた場合
                else if (resultPass) {
                    const runTracking = () => {
                        if (context) captureSuccessfulSearch(context, {
                            totalFareYen: resultPass.fare + resultPass.barrierFreeFee + resultPass.charge,
                            distanceKm: resultPass.totalEigyoKilo / 10,
                        });
                    };

                    if (typeof window.requestIdleCallback === "function") {
                        window.requestIdleCallback(runTracking);
                    } else {
                        setTimeout(runTracking, 50);
                    }

                    lastTrackedSearch.current = currentSearchKey;
                }
                // 3. エラーが返ってきた場合
                else if (error) {
                    const searchError = pendingErrorRef.current || new Error(error);
                    const runTrackingError = () => {
                        if (context) captureSearchError(searchError, context);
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
    }, [result, resultPass, splitResult, error, isLoading, getValues]);

    const currentType = selectedPeriod;
    const calculateButtonLabel = isRouteSplit
        ? `${({ ticket: "乗車券", pass1: "定期券１箇月", pass3: "定期券３箇月", pass6: "定期券６箇月" } satisfies Record<SearchType, string>)[currentType]}を計算`
        : "運賃計算をする";
    const isPeriodDisabled = currentType === "ticket";

    const handleTabChange = (tab: "ticket" | "pass") => {
        setResult(null);
        setSplitResult(null);
        setResultPass(null);
        setCorrectedStartPass("");
        setCorrectedEndPass("");
        setError(null);
        setServerTime(null);

        const nextPath = isRouteSplit
            ? (tab === "ticket" ? "/split/route/ticket" : "/split/route/pass")
            : (tab === "ticket" ? "/fare/ticket" : "/fare/pass");
        const nextSearchType: SearchType = tab === "ticket" ? "ticket" : (selectedPeriod === "ticket" ? "pass6" : selectedPeriod);

        setSelectedPeriod(nextSearchType);
        updateUrlAndState(nextPath, nextSearchType);
    };

    const handlePeriodChange = (period: "pass1" | "pass3" | "pass6") => {
        setSelectedPeriod(period);
        setValue("searchType", period);
        refreshValidationForTypeChange();
        setResult(null);
        setSplitResult(null);
        setResultPass(null);
        setCorrectedStartPass("");
        setCorrectedEndPass("");
        setError(null);
        setServerTime(null);
        // 準備済みの期間切り替えは、従来どおり選択した期間で再計算する。
        const values = getValues();
        if (values.startStation && values.segments?.[0]?.destinationStation
            && workerRef.current?.getState("pass").status === "ready") {
            void handleSubmit(onSubmit)();
        }
    };

    const changeForbiddenStations = useCallback((names: string[]) => {
        setValue("noSplitStations", names);
    }, [setValue]);
    const completeSplitRoute = isRouteSplit && formValues.startStation && formValues.segments?.length && formValues.segments.every(segment => segment.viaLine && segment.destinationStation)
        ? createApiRequestBody(formValues)?.fullPath ?? null : null;

    const lastSegment = formValues.segments?.[formValues.segments?.length - 1];
    const lastDestination = lastSegment?.destinationStation;

    const isUnderPathLimit = (formValues.segments?.length ?? 0) < 3000;

    const canAddTransfer = (lastDestination ? (lastDestination.lines?.length ?? 0) > 1 : false) && isUnderPathLimit;

    const canReverse = !!formValues.startStation &&
        (formValues.segments?.length ?? 0) > 0 &&
        formValues.segments.every((seg: { viaLine: Line | null, destinationStation: Station | null }) =>
            seg.viaLine &&
            seg.destinationStation &&
            seg.viaLine.stations?.includes(seg.destinationStation.name)
        );

    const handleFieldChange = (
        value: Station | Line | null,
        fieldOnChange: (value: Station | Line | null) => void,
        resetLogic: () => void
    ) => {
        fieldOnChange(value);
        resetLogic();
    };

    const resetOnStartStationChange = () => {
        setValue("segments", [{ viaLine: null, destinationStation: null }]);
    };

    const resetOnViaLineChange = (index: number) => {
        setValue(`segments.${index}.destinationStation`, null);
        const newSegments = getValues("segments").slice(0, index + 1);
        setValue("segments", newSegments);
    };

    const resetOnDestinationStationChange = (index: number) => {
        const newSegments = getValues("segments").slice(0, index + 1);
        setValue("segments", newSegments);
    };

    const addSegment = () => {
        append({ viaLine: null, destinationStation: null });
    };

    // フォームの入力値のみを逆転させる処理
    const handleReverseRoute = () => {
        if (!canReverse) return;

        const currentStart = getValues("startStation");
        const currentSegments = getValues("segments");

        if (!currentStart) return;

        const reversedSegments = [];
        const newStart = currentSegments[currentSegments.length - 1].destinationStation;

        for (let i = currentSegments.length - 1; i >= 0; i--) {
            const dest = i === 0 ? currentStart : currentSegments[i - 1].destinationStation;
            const startStationOfSeg = currentSegments[i].destinationStation;
            let line = currentSegments[i].viaLine;

            if (line && startStationOfSeg) {
                const lineName = line.name;
                const isYamanote = lineName.includes("山手線");
                const isKanjosen = lineName.includes("環状線");

                if (isYamanote || isKanjosen) {
                    const prefix = isYamanote ? "山手線" : "環状線";
                    const isOuter = lineName.includes("外");
                    const isInner = lineName.includes("内");
                    const targetDirection = isOuter ? "内" : isInner ? "外" : null;

                    if (targetDirection) {
                        const fullStation = getStationMap().get(startStationOfSeg.name) || startStationOfSeg;
                        const matchedLineName = fullStation.lines?.find(
                            l => l.includes(prefix) && l.includes(targetDirection)
                        );
                        if (matchedLineName) {
                            const newLine = lineData.find(l => l.name === matchedLineName);
                            if (newLine) {
                                line = newLine;
                            }
                        }
                    }
                }
            }

            reversedSegments.push({ viaLine: line, destinationStation: dest });
        }

        setValue("startStation", newStart, { shouldValidate: true });
        replace(reversedSegments);
        void trigger();
    };



    return (
        <>
            {/* 第1階層: 乗車券・定期券切り替えタブ */}
            <div className="grid grid-cols-2 gap-1.5 p-1 bg-slate-100 rounded-xl mb-4">
                <button
                    type="button"
                    onClick={() => handleTabChange("ticket")}
                    className={`py-2 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all cursor-pointer text-center ${currentType === "ticket"
                        ? "bg-white text-blue-600 shadow-sm font-bold"
                        : "text-slate-600 hover:text-slate-900 hover:bg-white/50"
                        }`}
                >
                    {"乗車券"}
                </button>
                <button
                    type="button"
                    onClick={() => handleTabChange("pass")}
                    className={`py-2 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all cursor-pointer text-center ${currentType !== "ticket"
                        ? "bg-white text-blue-600 shadow-sm font-bold"
                        : "text-slate-600 hover:text-slate-900 hover:bg-white/50"
                        }`}
                >
                    {"定期券"}
                </button>
            </div>

            {/* 第2階層: 定期券期間選択トグル */}
            <div className="h-11 mb-6">
                <div className="grid grid-cols-3 gap-1.5 p-1 bg-slate-50 border border-slate-200 rounded-xl">
                    <button
                        type="button"
                        onClick={() => handlePeriodChange("pass1")}
                        disabled={isPeriodDisabled}
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && currentType === "pass1"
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
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && currentType === "pass3"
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
                        className={`py-1.5 px-3 text-xs sm:text-sm font-medium rounded-lg transition-all text-center ${!isPeriodDisabled && currentType === "pass6"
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
                <div className="flex flex-col w-full">

                    {/* 乗車駅 */}
                    <Controller
                        name="startStation"
                        control={control}
                        rules={{
                            required: "乗車駅を入力してください",
                            validate: (selected) => {
                                if (!selected || !selected.name || selected.name.trim() === "") return "乗車駅を入力してください";
                                const exists = stationData.some(s => s.name === selected.name);
                                if (!exists) return "該当する駅が存在しません";
                                return true;
                            }
                        }}
                        render={({ field, fieldState }) => (
                            <div className="flex flex-col w-full">
                                <div className="flex items-center gap-5 w-full whitespace-nowrap">
                                    <label htmlFor="station-start-station-input" className="w-12 shrink-0">乗車駅</label>
                                    <div className="flex-1 w-full min-w-0">
                                        <SelectStation
                                            instanceId="start-station"
                                            value={field.value}
                                            onChange={(value) => handleFieldChange(value, field.onChange, resetOnStartStationChange)}
                                            hideMenuWhenEmpty={true}
                                        />
                                    </div>
                                </div>
                                <div className="min-h-4 ml-18">
                                    {fieldState.error && (
                                        <p className="text-red-500 text-xs">
                                            {fieldState.error.message}
                                        </p>
                                    )}
                                </div>
                            </div>
                        )}
                    />

                    {/* 経由路線と降車駅 */}
                    {fields.map((item, index) => {
                        const previousStation = index === 0
                            ? formValues.startStation
                            : formValues.segments?.[index - 1]?.destinationStation;

                        const previousLine = index > 0 ? formValues.segments?.[index - 1]?.viaLine : null;

                        const availableLineNames = new Set(previousStation?.lines || []);

                        const availableLines = previousStation
                            ? lineData
                                .filter(line => availableLineNames.has(line.name))
                                .filter(line => !previousLine || line.name !== previousLine.name)
                            : [];

                        const selectedLine = formValues.segments?.[index]?.viaLine;

                        const stationsOnLine = selectedLine
                            ? (selectedLine.stations
                                .map(name => getStationMap().get(name))
                                .filter(station => station !== undefined) as Station[])
                            : [];

                        const lineOptions = selectedLine && !availableLines.some(l => l.name === selectedLine.name)
                            ? [selectedLine, ...availableLines]
                            : availableLines;

                        const isLastStation = index === fields.length - 1;
                        const stationLabel = isLastStation ? "降車駅" : "経由駅";

                        return (
                            <div key={item.id} className="flex flex-col w-full">
                                {/* 路線（ラベルなしで、コンテナ幅いっぱいに広げる） */}
                                <div className="w-full">
                                    <Controller
                                        name={`segments.${index}.viaLine`}
                                        control={control}
                                        rules={{
                                            required: "経由路線を選択してください",
                                            validate: (value, values) => {
                                                if (!value || !value.name || value.name.trim() === "") return "経由路線を選択してください";
                                                const currentSearchType = getValues("searchType");
                                                const isPass = currentSearchType !== "ticket";
                                                const targetBaseName = value.name.split('_')[0];
                                                if (isPass && isShinkansen(value.name)) return "定期券の計算で新幹線は選択できません";
                                                if (isPass && isPrivateRailwayLine(value.name)) return "定期券の計算で会社線は選択できません";
                                                const currentPreviousStation = index === 0
                                                    ? values.startStation
                                                    : values.segments?.[index - 1]?.destinationStation;
                                                if (currentPreviousStation) {
                                                    const prevLines = currentPreviousStation.lines || [];
                                                    const hasLine = prevLines.some(l => l === value.name || l.split('_')[0] === targetBaseName || l === targetBaseName);
                                                    if (!hasLine) return "この路線は選択できません";
                                                }
                                                return true;
                                            }
                                        }}
                                        render={({ field, fieldState }) => (
                                            <div className="w-full">
                                                <SelectLine
                                                    instanceId={`via-line-${index}`}
                                                    options={lineOptions}
                                                    isDisabled={!previousStation}
                                                    value={field.value}
                                                    onChange={(value) => handleFieldChange(value, field.onChange, () => resetOnViaLineChange(index))}
                                                />
                                                <div className="min-h-4 ml-1">
                                                    {fieldState.error && <p className="text-red-500 text-xs mt-1">{fieldState.error.message}</p>}
                                                </div>
                                            </div>
                                        )}
                                    />
                                </div>

                                {/* 駅 */}
                                <Controller
                                    name={`segments.${index}.destinationStation`}
                                    control={control}
                                    rules={{
                                        required: `${stationLabel}を入力してください`,
                                        validate: (selected, values) => {
                                            if (!selected || !selected.name || selected.name.trim() === "") return `${stationLabel}を入力してください`;
                                            // 逆転直後は再描画前にも検証されるため、描画時の路線・駅を参照しない。
                                            const currentPreviousStation = index === 0
                                                ? values.startStation
                                                : values.segments?.[index - 1]?.destinationStation;
                                            const currentLine = values.segments?.[index]?.viaLine;
                                            if (currentPreviousStation && currentPreviousStation.name === selected.name) {
                                                return "路線の前後で同じ駅は選択できません";
                                            }
                                            if (currentLine && currentLine.stations.length > 0) {
                                                const exists = currentLine.stations.includes(selected.name);
                                                if (!exists) {
                                                    return "選択された路線にこの駅は存在しません";
                                                }
                                            }

                                            return true;
                                        }
                                    }}
                                    render={({ field, fieldState }) => (
                                        <div className="flex flex-col w-full">
                                            <div className="flex items-center gap-5 w-full whitespace-nowrap">
                                                <label htmlFor={`station-dest-station-${index}-input`} className="w-12 shrink-0">{stationLabel}</label>
                                                <div className="flex-1 w-full min-w-0">
                                                    <SelectStation
                                                        instanceId={`dest-station-${index}`}
                                                        options={stationsOnLine}
                                                        isDisabled={!selectedLine}
                                                        value={field.value}
                                                        onChange={(value) => handleFieldChange(value, field.onChange, () => resetOnDestinationStationChange(index))}
                                                    />
                                                </div>
                                            </div>
                                            <div className="min-h-4 ml-18">
                                                {fieldState.error && (
                                                    <p className="text-red-500 text-xs">
                                                        {fieldState.error.message}
                                                    </p>
                                                )}
                                            </div>
                                        </div>
                                    )}
                                />
                            </div>
                        );
                    })}

                    {/* 経路追加 ＆ 経路逆転 ボタン群 */}
                    <div className="flex items-center flex-wrap gap-3 my-2 w-full">
                        <button
                            type="button"
                            onClick={addSegment}
                            disabled={!canAddTransfer}
                            className="px-4 py-2 bg-slate-500 text-white rounded hover:bg-slate-600 disabled:bg-slate-300 transition-colors shadow-sm whitespace-nowrap"
                            title={!isUnderPathLimit ? "経路数の上限（3000件）に達しました" : "前の駅で乗り換え可能な路線がある場合に追加できます"}
                        >
                            {"経由路線を追加"}
                        </button>
                        <button
                            type="button"
                            onClick={handleReverseRoute}
                            disabled={!canReverse}
                            className="px-4 py-2 bg-white text-slate-700 border border-slate-300 rounded hover:bg-slate-50 disabled:bg-slate-50 disabled:text-slate-400 disabled:border-slate-200 flex items-center gap-2 transition-colors shadow-sm whitespace-nowrap"
                            title="入力フォームの乗車駅・降車駅と経路を逆転させます"
                        >
                            <RiArrowUpDownLine className="w-5 h-5" />
                            {"経路を逆転"}
                        </button>
                    </div>

                    {/* 計算モード選択（ラジオボタン） */}
                    <div className="my-4 flex flex-col items-start bg-slate-50 p-4 rounded-md border border-slate-200 w-full">
                        <p className="block text-base font-bold text-slate-700 mb-3">
                            {"計算モード"}
                        </p>
                        <div className="flex flex-col gap-3 w-full px-2">
                            <label className="inline-flex items-center cursor-pointer w-fit">
                                <input
                                    type="radio"
                                    value="normal"
                                    className="w-4 h-4 text-blue-600 bg-white border-gray-300 focus:ring-blue-500"
                                    {...register("calculationMode", {
                                        onChange: () => updateUrlAndState(pathname, currentType)
                                    })}
                                />
                                <span className="ms-3 text-base font-medium text-slate-700">
                                    通常 <span className="text-sm text-slate-500 font-normal">（発売可能なルートに自動補正）</span>
                                </span>
                            </label>

                            <label className="inline-flex items-center cursor-pointer w-fit">
                                <input
                                    type="radio"
                                    value="cheapest"
                                    className="w-4 h-4 text-blue-600 bg-white border-gray-300 focus:ring-blue-500"
                                    {...register("calculationMode", {
                                        onChange: () => updateUrlAndState(pathname, currentType)
                                    })}
                                />
                                <span className="ms-3 text-base font-medium text-slate-700">
                                    最安 <span className="text-sm text-slate-500 font-normal">（経路を延長して安くなる場合は適用）</span>
                                </span>
                            </label>

                            <label className="inline-flex items-center cursor-pointer w-fit">
                                <input
                                    type="radio"
                                    value="uncorrect"
                                    className="w-4 h-4 text-blue-600 bg-white border-gray-300 focus:ring-blue-500"
                                    {...register("calculationMode", {
                                        onChange: () => updateUrlAndState(pathname, currentType)
                                    })}
                                />
                                <span className="ms-3 text-base font-medium text-slate-700">
                                    補正禁止 <span className="text-sm text-red-700 font-normal">※上級者向け</span><span className="text-sm text-slate-500 font-normal">（入力経路のまま計算）</span>
                                </span>
                            </label>
                        </div>
                    </div>

                    {pathname === "/fare/ticket" && <details className="group w-full min-w-0 rounded border border-slate-200 bg-slate-50">
                        <summary className="cursor-pointer list-none rounded-xl px-4 py-3 text-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 [&::-webkit-details-marker]:hidden">
                            <span className="flex items-center justify-between gap-3">
                                <span className="text-base font-semibold">詳細オプション</span>
                                <RiArrowDownSLine aria-hidden="true" className="size-5 shrink-0 text-slate-500 transition-transform group-open:rotate-180" />
                            </span>
                        </summary>
                        <div className="border-t border-slate-200 px-4 py-3">
                            <TicketPricingOptions passengerType={formValues.passengerType} discountId={formValues.discountId} onChange={changePricing} />
                            <fieldset className="mt-5 min-w-0">
                                <div className="flex flex-wrap gap-4">
                                    <label className="flex cursor-pointer items-center gap-2 text-slate-800">
                                        <input type="checkbox" className="size-4 accent-blue-600" checked={formValues.departureSingleStation} onChange={event => { setValue("departureSingleStation", event.target.checked); clearTicketResult(); }} />
                                        乗車駅単駅指定
                                    </label>
                                    <label className="flex cursor-pointer items-center gap-2 text-slate-800">
                                        <input type="checkbox" className="size-4 accent-blue-600" checked={formValues.arrivalSingleStation} onChange={event => { setValue("arrivalSingleStation", event.target.checked); clearTicketResult(); }} />
                                        降車駅単駅指定
                                    </label>
                                </div>
                            </fieldset>
                        </div>
                    </details>}

                    {isRouteSplit && <>
                        <RouteSplitOptions
                            pricingOptions={!isPassPage ? <TicketPricingOptions passengerType={formValues.passengerType} discountId={formValues.discountId} onChange={changePricing} /> : undefined}
                            path={completeSplitRoute}
                            mode={formValues.calculationMode}
                            isPass={isPassPage}
                            maxSplits={formValues.maxSplits ?? 0}
                            names={formValues.noSplitStations ?? []}
                            onMaxSplitsChange={value => {
                                setValue("maxSplits", value);
                            }}
                            onNamesChange={changeForbiddenStations}
                        />
                    </>}
                    <button
                        type="submit"
                        className="w-full px-6 py-3 bg-blue-500 text-white rounded hover:bg-blue-600 disabled:bg-gray-400 disabled:text-white transition-colors mt-2 cursor-pointer disabled:cursor-not-allowed"
                        disabled={!isValid || isLoading || engineState === "preparing" || engineState === "failed"}
                    >
                        {engineState === "preparing"
                            ? "計算エンジンを準備中"
                            : isLoading
                                ? "計算中"
                                : calculateButtonLabel
                        }
                    </button>
                </div>
            </form>

            <div className={isRouteSplit ? "my-8" : "my-8 p-4"}>
                <p className="min-h-4 text-right text-xs text-gray-400">
                    {!isLoading && serverTime != null ? `計算時間: ${serverTime}ms` : null}
                </p>
                {isLoading && (isRouteSplit ? <CalculationProgress progress={progress} /> : <p className="py-5 border-t text-center text-gray-500">計算中...</p>)}

                {!isLoading && (error || engineError) && (
                    <div className="py-5 border-t text-center text-red-500">
                        <p>{error || (engineError && formatEngineError(new SearchOperationError(engineError)))}</p>
                    </div>
                )}

                {!isLoading && splitResult && (
                    <SplitResults
                        discountLabel={ticketDiscounts.find(discount => discount.id === formValues.discountId)?.resultLabel}
                        key={resultSearchId}
                        result={splitResult}
                        beforeLabel={isPassPage ? `分割前の${({ ticket: "乗車券", pass1: "定期券１箇月", pass3: "定期券３箇月", pass6: "定期券６箇月" } satisfies Record<SearchType, string>)[currentType]}` : "分割前の乗車券"}
                        searchedTypeLabel={isPassPage ? "定期券" : "乗車券"}
                    />
                )}
                {!isLoading && result && (
                    <div>
                        <h2 className="pt-5 text-2xl border-t">計算結果</h2>
                        <div className="flex justify-between items-center my-3 gap-2">
                            <div className="flex-1 text-right">
                                <div className={`font-bold flex justify-around flex-wrap ${result.departureStation.length > 6 ? 'text-lg sm:text-xl' : 'text-2xl'}`}>
                                    {result.departureStation.split('').map((char, idx) => (
                                        <span key={idx}>{char}</span>
                                    ))}
                                </div>
                            </div>

                            <ImArrowRight aria-hidden="true" className="text-sm shrink-0 text-black" />

                            <div className="flex-1 text-left text-wrap">
                                <div className={`font-bold flex justify-around flex-wrap ${result.arrivalStation.length > 6 ? 'text-lg sm:text-xl' : 'text-2xl'}`}>
                                    {result.arrivalStation.split('').map((char, idx) => (
                                        <span key={idx}>{char}</span>
                                    ))}
                                </div>
                            </div>
                        </div>
                        <span>経由：{result.printedViaLines.length === 0 ? "ーーー" : result.printedViaLines.join("・")}</span>
                        <div className="flex justify-between items-start mt-2 gap-2">
                            <div className="min-w-0">
                                <div>{result.validDays + " 日間有効"}</div>
                                {result.stopoverRestriction && <div className="ml-3 shrink-0">{result.stopoverRestriction}</div>}
                            </div>
                            <div className="shrink-0 text-right">
                                <div className="text-xl">¥{result.fare > 0 ? result.fare.toLocaleString() : "***"}</div>
                                {result.discountApplied && (
                                    <div>{ticketDiscounts.find(discount => discount.id === formValues.discountId)?.resultLabel}</div>
                                )}
                            </div>
                        </div>
                        <RouteDistanceTable title="入力経路" distances={result.inputDistances} />
                        <RouteDistanceTable title="計算結果" distances={result.correctedDistances} />
                    </div>
                )}

                {!isLoading && resultPass && (
                    <div>
                        <h2 className="pt-5 text-2xl border-t">計算結果</h2>
                        <div className="flex justify-between items-center my-3 gap-2">
                            <div className="flex-1 text-right">
                                <div className={`font-bold flex justify-around flex-wrap ${correctedStartPass.length > 6 ? 'text-lg sm:text-xl' : 'text-2xl'}`}>
                                    {correctedStartPass.split('').map((char, idx) => (
                                        <span key={idx}>{char}</span>
                                    ))}
                                </div>
                            </div>

                            <div className="text-2xl shrink-0 text-center text-slate-400">↔</div>

                            <div className="flex-1 text-left text-wrap">
                                <div className={`font-bold flex justify-around flex-wrap ${correctedEndPass.length > 6 ? 'text-lg sm:text-xl' : 'text-2xl'}`}>
                                    {correctedEndPass.split('').map((char, idx) => (
                                        <span key={idx}>{char}</span>
                                    ))}
                                </div>
                            </div>
                        </div>
                        <span>経由：{!resultPass.printedViaLines || resultPass.printedViaLines.length === 0 ? "ーーー" : resultPass.printedViaLines.join("・")}</span>
                        <span className="flex justify-between items-center mt-2">
                            <span>{(({ pass1: 1, pass3: 3, pass6: 6 } as Record<string, number>)[formValues.searchType] || 1) + " 箇月有効"}</span>
                            <span className="text-xl">¥{(resultPass.fare + resultPass.barrierFreeFee + resultPass.charge).toLocaleString()}</span>
                        </span>
                        <RouteDistanceTable title="入力経路" distances={resultPass.inputDistances} />
                        <RouteDistanceTable title="計算結果" distances={resultPass.correctedDistances} />
                    </div>
                )}
            </div>
            <div className="mt-8 pt-6 border-t border-gray-200 text-sm text-gray-500">
                <h2 className="font-bold text-gray-600 mb-2">💡 当システムについて</h2>
                <p className="mb-4 leading-relaxed">
                    {"乗車駅と降車駅、および経由する路線を入力するだけで、JRの運賃を計算するプログラムです。一筆書ききっぷの計算に最適です。"}
                </p>

                <h2 className="font-bold text-gray-600 mb-2">ご利用手順</h2>
                <ol className="list-decimal list-inside space-y-1 ml-1">
                    <li><strong>駅・路線の入力:</strong> 乗車駅から降車駅までの経路を入力してください。</li>
                    <li><strong>経路の追加:</strong> 「経由路線を追加」ボタンで複数の路線を乗り継ぐことができます。</li>
                    <li><strong>経路の逆転:</strong> 経路を逆にしたい場合は「⇅ 経路を逆転」ボタンを押してください。</li>
                    <li><strong>{isRouteSplit ? "分割の計算:" : "運賃の計算:"}</strong> 「{calculateButtonLabel}」ボタンを押すと、{isRouteSplit ? "最安の分割パターンと運賃が算出されます。" : "営業キロと運賃が算出されます。"}</li>
                </ol>
            </div>
        </>
    );
}
