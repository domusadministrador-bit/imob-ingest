import { setWorkerUrl } from "maplibre-gl";
import workerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?url";
import { useMemo, useState } from "react";
import { Button } from "@/components/ui/button";
import { Map as BaseMap, MapControls, MapPopup, useMap } from "@/components/ui/map";
import type { MapData } from "../../api/client";
import { SaveButton } from "../saved/SaveButton";
import { formatMoney, formatPercent, precisionLabels, typeLabels } from "./format";
import { ListingLayers, type MapPosition } from "./ListingLayers";

// O MapLibre 6 carrega o worker de um arquivo próprio. Depois do empacotamento ele não
// fica ao lado do arquivo principal: o Vite publica o arquivo e o endereço é informado
// aqui, antes de o mapa nascer (sem isso, o componente buscaria o worker num CDN).
setWorkerUrl(workerUrl);

export type { MapPosition };

type Props = {
  data?: MapData;
  initial: MapPosition;
  selectedId?: string;
  areaActive: boolean;
  onMove: (pos: MapPosition) => void;
  onSelect: (id: string | undefined) => void;
  onSearchArea: (bbox: string) => void;
  onClearArea: () => void;
  savedIds?: Set<string>;
  onToggleSave?: (id: string, saved: boolean) => void;
};

// Mapa base gratuito da OpenFreeMap, sem chave nem conta, claro ou escuro conforme o tema.
// Substitui o padrão do mapcn (CARTO), que pede chave. Se o serviço falhar, troque aqui
// por outro estilo compatível com o MapLibre.
const STYLES = {
  light: "https://tiles.openfreemap.org/styles/positron",
  dark: "https://tiles.openfreemap.org/styles/dark",
};

export function MapView({
  data, initial, selectedId, areaActive, onMove, onSelect, onSearchArea, onClearArea, savedIds, onToggleSave,
}: Props) {
  const [moved, setMoved] = useState(false);
  const selected = useMemo(
    () => (selectedId ? data?.features?.find((f) => f.properties.id === selectedId) : undefined),
    [data, selectedId],
  );
  const coords = selected?.geometry.coordinates;

  return (
    <BaseMap styles={STYLES} center={[initial.lng, initial.lat]} zoom={initial.z} className="h-full w-full">
      <ListingLayers data={data} selectedId={selectedId} onSelect={onSelect} onMove={onMove} onUserMove={() => setMoved(true)} />
      <MapControls position="top-right" showZoom />
      <AreaButtons moved={moved} areaActive={areaActive}
        onSearchArea={(bbox) => { onSearchArea(bbox); setMoved(false); }} onClearArea={onClearArea} />
      {selected && coords && coords.length === 2 && (
        <MapPopup key={selected.properties.id} longitude={coords[0]} latitude={coords[1]}
          closeButton closeOnClick={false} onClose={() => onSelect(undefined)} className="w-60">
          <div className="flex items-center justify-between gap-2 pr-6">
            <p className="text-xs text-muted-foreground uppercase">{typeLabels[selected.properties.property_type] ?? "Imóvel"}</p>
            {onToggleSave && (
              <SaveButton saved={!!savedIds?.has(selected.properties.id)} className="-my-1"
                onToggle={() => onToggleSave(selected.properties.id, !!savedIds?.has(selected.properties.id))} />
            )}
          </div>
          <p className="text-base font-semibold tabular-nums">{formatMoney(selected.properties.price_cents)}</p>
          {selected.properties.discount_bp > 0 && (
            <p className="text-sm text-primary">{formatPercent(selected.properties.discount_bp)} abaixo da avaliação</p>
          )}
          {!selected.properties.exact && (
            <p className="mt-1 text-xs text-muted-foreground">
              {precisionLabels[selected.properties.precision] ?? "Local aproximado"}. A área no mapa mostra a incerteza.
            </p>
          )}
        </MapPopup>
      )}
    </BaseMap>
  );
}

// "Buscar nesta área" aparece depois que a pessoa move o mapa; a lista passa a mostrar só
// os imóveis da área visível.
function AreaButtons({ moved, areaActive, onSearchArea, onClearArea }: {
  moved: boolean; areaActive: boolean; onSearchArea: (bbox: string) => void; onClearArea: () => void;
}) {
  const { map } = useMap();
  if (!moved && !areaActive) return null;
  const searchHere = () => {
    if (!map) return;
    const b = map.getBounds();
    onSearchArea([b.getWest(), b.getSouth(), b.getEast(), b.getNorth()].map(round).join(","));
  };
  return (
    <div className="absolute top-3 left-1/2 z-10 flex -translate-x-1/2 gap-2">
      {moved && <Button size="sm" className="rounded-full shadow-md" onClick={searchHere}>Buscar nesta área</Button>}
      {areaActive && (
        <Button size="sm" variant="outline" className="rounded-full bg-background shadow-md" onClick={onClearArea}>
          Limpar área
        </Button>
      )}
    </div>
  );
}

const round = (v: number) => Math.round(v * 1e5) / 1e5;
