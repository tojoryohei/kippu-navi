import kanaData from "@/app/fare/data/kanas.json";
import privateViaData from "../../../../calculation-engine/internal/graphdata/private_via.json";
import type { Kana } from "@/app/types";

function createRouteKey(
  line: string,
  station0: string,
  station1: string,
): string {
  return [line, ...[station0, station1].sort()].join("-");
}

let kanas: Map<string, string> | undefined;
const privateLineCodes = new Set(Object.keys(privateViaData.lines));
const privateLineNames = new Set(privateLineCodes);
// 近鉄大阪線・近鉄山田線など、複数の表示路線が同じ会社線のカナコードを使う。
for (const { line, kana } of kanaData) {
  if (privateLineCodes.has(kana)) privateLineNames.add(line.split("_")[0]);
}

function getKanas(): Map<string, string> {
  if (kanas) return kanas;
  kanas = new Map();
  try {
    for (const kana of kanaData as Kana[]) {
      const key = createRouteKey(kana.line, kana.station0, kana.station1);
      kanas.set(key, kana.kana);
    }
  } catch (error) {
    console.error("kanas.jsonの読み込みエラー：", error);
  }
  return kanas;
}

export function getKana(
  line: string,
  stationName0: string,
  stationName1: string,
): string | undefined {
  return getKanas().get(createRouteKey(line, stationName0, stationName1));
}

export function isPrivateRailwayLine(lineName: string): boolean {
  return privateLineNames.has(lineName.split("_")[0]);
}

export function isShinkansen(lineName: string): boolean {
  return lineName.includes("新幹");
}
