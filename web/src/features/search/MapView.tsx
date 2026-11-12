import type { FeatureCollection } from "geojson";
import {
  Map as MapLibreMap,
  NavigationControl,
  type ExpressionSpecification,
  type FilterSpecification,
  type GeoJSONSource,
  type MapLayerMouseEvent,
  setWorkerUrl,
} from "maplibre-gl";
import "maplibre-gl/dist/maplibre-gl.css";
import workerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?url";

// O MapLibre 6 carrega o worker de um arquivo próprio, procurado ao lado do arquivo
// principal. Depois do empacotamento ele não fica lá: o Vite publica o arquivo e o
// endereço é informado aqui.
setWorkerUrl(workerUrl);
import { useEffect, useRef, useState } from "react";
import type { MapData } from "../../api/client";

export type MapPosition = { lat: number; lng: number; z: number };

type Props = {
  data?: MapData;
  initial: MapPosition;
  selectedId?: string;
  areaActive: boolean;
  onMove: (pos: MapPosition) => void;
  onSelect: (id: string) => void;
  onSearchArea: (bbox: string) => void;
  onClearArea: () => void;
};

// Mapa base gratuito (OpenFreeMap). A URL do estilo é configuração: se o serviço falhar,
// troque por outro (Protomaps) em VITE_MAP_STYLE_URL, sem mexer no código.
const STYLE_URL = import.meta.env.VITE_MAP_STYLE_URL || "https://tiles.openfreemap.org/styles/liberty";

const EMPTY: FeatureCollection = { type: "FeatureCollection", features: [] };

// Raio de incerteza em metros convertido para pixels por nível de zoom. Metros por pixel
// no zoom 0 = 78.271,5; dividido por 0,87 (cos 30°) para o círculo nunca ficar menor
// que a área real nas latitudes do Brasil.
const M_PER_PX_Z0 = 78271.517 * 0.87;
const radius: ExpressionSpecification = ["coalesce", ["get", "radius_m"], 1000];
const areaRadius: ExpressionSpecification = [
  "interpolate", ["exponential", 2], ["zoom"],
  0, ["/", radius, M_PER_PX_Z0],
  22, ["/", ["*", radius, 4194304], M_PER_PX_Z0],
];

export function MapView({ data, initial, selectedId, areaActive, onMove, onSelect, onSearchArea, onClearArea }: Props) {
  const container = useRef<HTMLDivElement>(null);
  const map = useRef<MapLibreMap | null>(null);
  const [ready, setReady] = useState(false);
  const [moved, setMoved] = useState(false);
  const handlers = useRef({ onMove, onSelect });
  handlers.current = { onMove, onSelect };

  useEffect(() => {
    if (!container.current) return;
    const m = new MapLibreMap({ container: container.current, style: STYLE_URL, center: [initial.lng, initial.lat], zoom: initial.z });
    map.current = m;
    m.addControl(new NavigationControl({ showCompass: false }), "top-right");
    m.on("load", () => {
      m.addSource("imoveis", { type: "geojson", data: EMPTY, cluster: true, clusterMaxZoom: 13, clusterRadius: 50 });
      const single: FilterSpecification = ["!", ["has", "point_count"]];
      // Precisão de bairro ou cidade: área, nunca pino (AGENTS.md, seção 2, regra 8).
      m.addLayer({ id: "area", type: "circle", source: "imoveis", filter: ["all", single, ["==", ["get", "exact"], false]],
        paint: { "circle-radius": areaRadius, "circle-color": "#0284c7", "circle-opacity": 0.12,
          "circle-stroke-color": "#0284c7", "circle-stroke-width": 1, "circle-stroke-opacity": 0.5 } });
      m.addLayer({ id: "grupos", type: "circle", source: "imoveis", filter: ["has", "point_count"],
        paint: { "circle-color": "#0369a1", "circle-opacity": 0.85,
          "circle-radius": ["step", ["get", "point_count"], 14, 50, 18, 500, 24] } });
      m.addLayer({ id: "grupos-total", type: "symbol", source: "imoveis", filter: ["has", "point_count"],
        layout: { "text-field": ["get", "point_count_abbreviated"], "text-size": 12, "text-font": ["Noto Sans Regular"] },
        paint: { "text-color": "#ffffff" } });
      m.addLayer({ id: "pinos", type: "circle", source: "imoveis", filter: ["all", single, ["==", ["get", "exact"], true]],
        paint: { "circle-radius": 6, "circle-color": "#0284c7", "circle-stroke-color": "#ffffff", "circle-stroke-width": 2 } });
      m.addLayer({ id: "selecionado", type: "circle", source: "imoveis", filter: ["==", ["get", "id"], ""],
        paint: { "circle-radius": 9, "circle-color": "rgba(0,0,0,0)", "circle-stroke-color": "#f59e0b", "circle-stroke-width": 3 } });
      setReady(true);
    });

    const select = (e: MapLayerMouseEvent) => {
      const id = e.features?.[0]?.properties?.id;
      if (typeof id === "string") handlers.current.onSelect(id);
    };
    m.on("click", "pinos", select);
    m.on("click", "area", select);
    m.on("click", "grupos", async (e: MapLayerMouseEvent) => {
      const f = e.features?.[0];
      const source = m.getSource("imoveis") as GeoJSONSource;
      if (!f || f.geometry.type !== "Point") return;
      const zoom = await source.getClusterExpansionZoom(f.properties?.cluster_id);
      m.easeTo({ center: f.geometry.coordinates as [number, number], zoom });
    });
    for (const layer of ["pinos", "area", "grupos"]) {
      m.on("mouseenter", layer, () => (m.getCanvas().style.cursor = "pointer"));
      m.on("mouseleave", layer, () => (m.getCanvas().style.cursor = ""));
    }
    m.on("moveend", (e: { originalEvent?: unknown }) => {
      const c = m.getCenter();
      handlers.current.onMove({ lat: round(c.lat), lng: round(c.lng), z: Math.round(m.getZoom() * 10) / 10 });
      if (e.originalEvent) setMoved(true);
    });

    // O mapa fica escondido no celular até o usuário abrir; ao aparecer, recalcula o tamanho.
    const observer = new ResizeObserver(() => m.resize());
    observer.observe(container.current);
    return () => {
      observer.disconnect();
      m.remove();
      map.current = null;
    };
    // O mapa é criado uma vez; a posição inicial vem da URL só na abertura.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (!ready || !map.current) return;
    (map.current.getSource("imoveis") as GeoJSONSource).setData((data as unknown as FeatureCollection) ?? EMPTY);
  }, [data, ready]);

  useEffect(() => {
    if (!ready || !map.current) return;
    map.current.setFilter("selecionado", ["==", ["get", "id"], selectedId ?? ""]);
  }, [selectedId, ready]);

  const searchHere = () => {
    if (!map.current) return;
    const b = map.current.getBounds();
    onSearchArea([b.getWest(), b.getSouth(), b.getEast(), b.getNorth()].map(round).join(","));
    setMoved(false);
  };

  return (
    <div className="relative h-full w-full">
      <div ref={container} className="h-full w-full" aria-label="Mapa dos imóveis" role="region" />
      <div className="absolute left-1/2 top-3 flex -translate-x-1/2 gap-2">
        {moved && (
          <button type="button" onClick={searchHere} className="rounded-full bg-white px-4 py-1.5 text-sm shadow">
            Buscar nesta área
          </button>
        )}
        {areaActive && (
          <button type="button" onClick={onClearArea} className="rounded-full bg-white px-4 py-1.5 text-sm shadow">
            Limpar área
          </button>
        )}
      </div>
    </div>
  );
}

const round = (v: number) => Math.round(v * 1e5) / 1e5;
