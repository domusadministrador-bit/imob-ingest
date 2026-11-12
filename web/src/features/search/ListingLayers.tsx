import type { FeatureCollection } from "geojson";
import type { ExpressionSpecification, FilterSpecification, GeoJSONSource, MapLayerMouseEvent } from "maplibre-gl";
import { useEffect, useRef } from "react";
import { useMap } from "@/components/ui/map";
import type { MapData } from "../../api/client";

export type MapPosition = { lat: number; lng: number; z: number };

type Props = {
  data?: MapData;
  selectedId?: string;
  onSelect: (id: string) => void;
  onMove: (pos: MapPosition) => void;
  onUserMove: () => void;
};

const SOURCE = "imoveis";
const LAYERS = ["area", "grupos", "grupos-total", "pinos", "selecionado"] as const;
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

const COLORS = {
  light: { pin: "#0369a1", area: "#0284c7", cluster: "#0369a1", halo: "#ffffff" },
  dark: { pin: "#38bdf8", area: "#38bdf8", cluster: "#0284c7", halo: "#0f172a" },
};

// Camadas dos imóveis sobre o mapa do mapcn: grupos, pinos e áreas de incerteza. São
// refeitas quando o mapa base troca (tema claro ou escuro).
export function ListingLayers({ data, selectedId, onSelect, onMove, onUserMove }: Props) {
  const { map, isLoaded, resolvedTheme } = useMap();
  const handlers = useRef({ onSelect, onMove, onUserMove });
  handlers.current = { onSelect, onMove, onUserMove };
  const latest = useRef({ data, selectedId });
  latest.current = { data, selectedId };

  useEffect(() => {
    if (!map || !isLoaded) return;
    const c = COLORS[resolvedTheme === "dark" ? "dark" : "light"];
    const single: FilterSpecification = ["!", ["has", "point_count"]];

    map.addSource(SOURCE, {
      type: "geojson", cluster: true, clusterMaxZoom: 13, clusterRadius: 50,
      data: (latest.current.data as unknown as FeatureCollection) ?? EMPTY,
    });
    // Precisão de bairro ou cidade: área, nunca pino (AGENTS.md, seção 2, regra 8).
    map.addLayer({ id: "area", type: "circle", source: SOURCE, filter: ["all", single, ["==", ["get", "exact"], false]],
      paint: { "circle-radius": areaRadius, "circle-color": c.area, "circle-opacity": 0.08,
        "circle-stroke-color": c.area, "circle-stroke-width": 1.5, "circle-stroke-opacity": 0.6 } });
    map.addLayer({ id: "grupos", type: "circle", source: SOURCE, filter: ["has", "point_count"],
      paint: { "circle-color": c.cluster, "circle-opacity": 0.9, "circle-stroke-color": c.halo, "circle-stroke-width": 2,
        "circle-radius": ["step", ["get", "point_count"], 15, 50, 19, 500, 25] } });
    map.addLayer({ id: "grupos-total", type: "symbol", source: SOURCE, filter: ["has", "point_count"],
      layout: { "text-field": ["get", "point_count_abbreviated"], "text-size": 12, "text-font": ["Noto Sans Bold"],
        "text-allow-overlap": true },
      paint: { "text-color": "#ffffff" } });
    map.addLayer({ id: "pinos", type: "circle", source: SOURCE, filter: ["all", single, ["==", ["get", "exact"], true]],
      paint: { "circle-radius": 7, "circle-color": c.pin, "circle-stroke-color": c.halo, "circle-stroke-width": 2.5 } });
    map.addLayer({ id: "selecionado", type: "circle", source: SOURCE,
      filter: ["==", ["get", "id"], latest.current.selectedId ?? ""],
      paint: { "circle-radius": 11, "circle-color": "rgba(0,0,0,0)", "circle-stroke-color": "#f59e0b", "circle-stroke-width": 3 } });

    const select = (e: MapLayerMouseEvent) => {
      const id = e.features?.[0]?.properties?.id;
      if (typeof id === "string") handlers.current.onSelect(id);
    };
    const expand = async (e: MapLayerMouseEvent) => {
      const f = e.features?.[0];
      if (!f || f.geometry.type !== "Point") return;
      const zoom = await (map.getSource(SOURCE) as GeoJSONSource).getClusterExpansionZoom(f.properties?.cluster_id);
      map.easeTo({ center: f.geometry.coordinates as [number, number], zoom });
    };
    const pointer = () => (map.getCanvas().style.cursor = "pointer");
    const noPointer = () => (map.getCanvas().style.cursor = "");
    const moveEnd = (e: { originalEvent?: unknown }) => {
      const center = map.getCenter();
      handlers.current.onMove({ lat: round(center.lat), lng: round(center.lng), z: Math.round(map.getZoom() * 10) / 10 });
      if (e.originalEvent) handlers.current.onUserMove();
    };

    map.on("click", "pinos", select);
    map.on("click", "area", select);
    map.on("click", "grupos", expand);
    for (const layer of ["pinos", "area", "grupos"]) {
      map.on("mouseenter", layer, pointer);
      map.on("mouseleave", layer, noPointer);
    }
    map.on("moveend", moveEnd);
    // No celular o mapa fica escondido até a pessoa abrir; ao aparecer, recalcula o tamanho.
    const observer = new ResizeObserver(() => map.resize());
    observer.observe(map.getContainer());

    return () => {
      observer.disconnect();
      map.off("click", "pinos", select);
      map.off("click", "area", select);
      map.off("click", "grupos", expand);
      for (const layer of ["pinos", "area", "grupos"]) {
        map.off("mouseenter", layer, pointer);
        map.off("mouseleave", layer, noPointer);
      }
      map.off("moveend", moveEnd);
      // Na troca de mapa base as camadas já sumiram; só remove o que ainda existe.
      if (!map.style) return;
      for (const id of [...LAYERS].reverse()) if (map.getLayer(id)) map.removeLayer(id);
      if (map.getSource(SOURCE)) map.removeSource(SOURCE);
    };
  }, [map, isLoaded, resolvedTheme]);

  useEffect(() => {
    if (!map || !isLoaded) return;
    (map.getSource(SOURCE) as GeoJSONSource | undefined)?.setData((data as unknown as FeatureCollection) ?? EMPTY);
  }, [map, isLoaded, data]);

  useEffect(() => {
    if (!map || !isLoaded || !map.getLayer("selecionado")) return;
    map.setFilter("selecionado", ["==", ["get", "id"], selectedId ?? ""]);
  }, [map, isLoaded, selectedId]);

  return null;
}

const round = (v: number) => Math.round(v * 1e5) / 1e5;
