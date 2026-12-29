import type { SearchErrorDetails } from "./search-errors";

// UAは失敗後の分類にだけ使い、実行できる旧ブラウザは制限しない。
function legacyEnvironment(
  userAgent: string,
  feature: "worker_import" | "wasm",
): "ios" | "browser" | undefined {
  const webKitMinimum = feature === "worker_import" ? 15 : 16;
  const ios = /(?:iPhone|iPad|iPod).*OS (\d+)[_\d]*/.exec(userAgent);
  if (ios) return Number(ios[1]) < webKitMinimum ? "ios" : undefined;
  const chromium = /(?:Chrome|Chromium)\/(\d+)/.exec(userAgent);
  if (chromium)
    return feature === "wasm" && Number(chromium[1]) < 97
      ? "browser"
      : undefined;
  const firefox = /Firefox\/(\d+)/.exec(userAgent);
  if (firefox)
    return feature === "wasm" && Number(firefox[1]) < 102
      ? "browser"
      : undefined;
  const safari = /Version\/(\d+).*Safari\//.exec(userAgent);
  if (safari && /AppleWebKit\//.test(userAgent))
    return Number(safari[1]) < webKitMinimum ? "browser" : undefined;
  return undefined;
}

function unsupportedMessage(legacy: "ios" | "browser") {
  return legacy === "ios"
    ? "この端末で計算するにはiOS 16以降が必要です。iOSを更新してからご利用ください。"
    : "このブラウザでは計算機能を利用できません。Safari 16以降、Chrome 97以降、Firefox 102以降など、対応するブラウザでご利用ください。アプリ内で開いている場合は、端末の標準ブラウザで開き直してください。";
}

// Safari 15未満ではWorker内でこのモジュール自体をimportできないため、画面側で判定する。
export function normalizeWorkerImportError(
  details: SearchErrorDetails,
  userAgent: string,
): SearchErrorDetails {
  if (
    details.code !== "worker_runtime_failed" ||
    details.stage !== "worker_bootstrap" ||
    details.diagnostics?.workerBootstrapStage !== "environment_import" ||
    details.exceptionName !== "Error" ||
    details.diagnostics.moduleResources?.some(
      ({ status }) => status && status >= 400,
    ) ||
    !/^Could not import the module '\.\/wasm-environment-[\w-]+\.js'\.$/.test(
      details.message,
    )
  )
    return details;
  const legacy = legacyEnvironment(userAgent, "worker_import");
  if (!legacy) return details;
  return {
    ...details,
    code: "unsupported_environment",
    message: unsupportedMessage(legacy),
    exceptionName: "UnsupportedEnvironmentError",
    retryable: false,
  };
}

/** 既知の旧環境のCSP拒否だけを利用環境の案内に置き換える。元の例外はcauseに保持する。 */
export function normalizeWasmEnvironmentError(
  error: unknown,
  userAgent: string,
): unknown {
  const legacy = legacyEnvironment(userAgent, "wasm");
  const message = error instanceof Error ? error.message : "";
  const restricted =
    error instanceof Error &&
    (error.name === "EvalError" || error.name === "CompileError") &&
    /(?:unsafe-eval|content security policy|\bcsp\b|wasm.{0,30}(?:disallow|block)|webassembly.{0,30}(?:disallow|block))/i.test(
      message,
    );
  if (!legacy || !restricted) return error;
  return Object.assign(new Error(unsupportedMessage(legacy)), {
    name: "UnsupportedEnvironmentError",
    cause: error,
  });
}

export async function checkWasmEnvironment(userAgent: string): Promise<void> {
  if (typeof WebAssembly === "undefined") {
    throw Object.assign(
      new Error(
        "このブラウザでは WebAssembly が使えないため、計算できません。",
      ),
      { name: "UnsupportedEnvironmentError" },
    );
  }
  try {
    // (func (export "probe") (result i32) i32.const 1) を実体化し、関数本体まで実行する。
    // 本体と同じバイト列のinstantiate経路を使い、空モジュールのcompileだけで判定しない。
    const { instance } = await WebAssembly.instantiate(
      new Uint8Array([
        0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 127, 3, 2, 1, 0, 7, 9,
        1, 5, 112, 114, 111, 98, 101, 0, 0, 10, 6, 1, 4, 0, 65, 1, 11,
      ]).buffer,
    );
    if ((instance.exports.probe as () => number)() !== 1)
      throw new Error("計算環境の確認用WASMが不正な値を返しました。");
  } catch (error) {
    throw normalizeWasmEnvironmentError(error, userAgent);
  }
}
