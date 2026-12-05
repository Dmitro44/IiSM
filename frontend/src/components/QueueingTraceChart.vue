<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { TracePoint } from "../services/queueingService";
import { formatNumber } from "../utils/format";

const props = defineProps<{ trace: TracePoint[] }>();

const WIDTH = 640;
const LANE_HEIGHT = 64;
const LANE_GAP = 12;
const PAD = { left: 62, right: 12, top: 16, bottom: 32 };
const HEIGHT = PAD.top + 2 * LANE_HEIGHT + LANE_GAP + PAD.bottom;
const plotWidth = WIDTH - PAD.left - PAD.right;
const plotHeight = 2 * LANE_HEIGHT + LANE_GAP;

const lanes = [0, 1];

const lastTime = computed(() => props.trace.at(-1)?.time ?? 0);
const zoom = ref<{ start: number; end: number } | null>(null);
const domain = computed(() => zoom.value ?? { start: 0, end: lastTime.value });

// Новый прогон — новый масштаб: старое окно к нему не относится.
watch(
  () => props.trace,
  () => {
    zoom.value = null;
    hovered.value = null;
  },
);

function x(time: number): number {
  const span = domain.value.end - domain.value.start;
  return PAD.left + (span > 0 ? ((time - domain.value.start) / span) * plotWidth : 0);
}

function timeAt(px: number): number {
  const span = domain.value.end - domain.value.start;
  const ratio = Math.min(Math.max((px - PAD.left) / plotWidth, 0), 1);
  return domain.value.start + ratio * span;
}

function laneTop(lane: number): number {
  return PAD.top + lane * (LANE_HEIGHT + LANE_GAP);
}

function laneLabel(slot: number): string {
  if (slot === 1) return "заявка I";
  if (slot === 2) return "заявка II";
  return "свободен";
}

function slotClass(slot: number): string {
  if (slot === 1) return "lane-first";
  if (slot === 2) return "lane-second";
  return "lane-free";
}

type Segment = {
  index: number;
  key: string;
  x: number;
  width: number;
  slots: number[];
  time: number;
  nextTime: number;
};

// Между соседними событиями состояние не меняется, поэтому отрезок — это
// прямоугольник во всю ширину интервала на каждой из двух дорожек.
const segments = computed<Segment[]>(() => {
  const { start, end } = domain.value;
  const result: Segment[] = [];
  for (let i = 0; i < props.trace.length - 1; i++) {
    const point = props.trace[i];
    const next = props.trace[i + 1];
    const from = Math.max(point.time, start);
    const to = Math.min(next.time, end);

    if (to > from) {
      const left = x(from);
      result.push({
        index: i,
        key: `${i}:${point.time}`,
        x: left,
        width: Math.max(x(to) - left, 0),
        slots: [point.slots?.[0] ?? 0, point.slots?.[1] ?? 0],
        time: point.time,
        nextTime: next.time,
      });
    }
  }
  return result;
});

const hovered = ref<number | null>(null);
const selection = ref<{ from: number; to: number } | null>(null);
const dragAnchor = ref<number | null>(null);

function pointerTime(event: PointerEvent): number {
  const svg = event.currentTarget as SVGSVGElement;
  const rect = svg.getBoundingClientRect();
  return timeAt(((event.clientX - rect.left) / rect.width) * WIDTH);
}

function onPointerDown(event: PointerEvent) {
  const svg = event.currentTarget as SVGSVGElement;
  svg.setPointerCapture?.(event.pointerId);
  const anchor = pointerTime(event);
  dragAnchor.value = anchor;
  selection.value = { from: anchor, to: anchor };
  hovered.value = null;
}

function onPointerMove(event: PointerEvent) {
  if (dragAnchor.value !== null) {
    const current = pointerTime(event);
    selection.value = {
      from: Math.min(dragAnchor.value, current),
      to: Math.max(dragAnchor.value, current),
    };
    return;
  }

  const svg = event.currentTarget as SVGSVGElement;
  const rect = svg.getBoundingClientRect();
  const px = ((event.clientX - rect.left) / rect.width) * WIDTH;
  hovered.value = segmentIndexAt(px);
}

function onPointerUp() {
  const chosen = selection.value;
  dragAnchor.value = null;
  selection.value = null;
  if (!chosen) return;

  const span = domain.value.end - domain.value.start;
  if (chosen.to - chosen.from > span * 0.01) {
    zoom.value = { start: chosen.from, end: chosen.to };
  }
}

function segmentIndexAt(px: number): number | null {
  const points = props.trace;
  if (points.length < 2) return null;
  if (px < PAD.left || px > WIDTH - PAD.right) return null;

  const time = timeAt(px);
  if (time < points[0].time || time >= points[points.length - 1].time) return null;

  let index = 0;
  for (let i = 0; i < points.length - 1; i++) {
    if (points[i].time > time) break;
    index = i;
  }
  return index;
}

const highlight = computed(() =>
  hovered.value === null
    ? null
    : (segments.value.find((segment) => segment.index === hovered.value) ?? null),
);

const info = computed(() => {
  if (selection.value) {
    return `выделено ${formatNumber(selection.value.from, 2)}–${formatNumber(selection.value.to, 2)} мин: отпустите, чтобы приблизить`;
  }
  if (!highlight.value) return "";
  const segment = highlight.value;
  return `t = ${intervalLabel(segment.time, segment.nextTime)} · канал 1: ${laneLabel(segment.slots[0])} · канал 2: ${laneLabel(segment.slots[1])}`;
});

// Соседние события бывают почти одновременными, поэтому знаков после запятой
// берём столько, сколько нужно, чтобы концы интервала не слиплись.
function intervalLabel(start: number, end: number): string {
  for (let digits = 1; digits <= 3; digits++) {
    const from = formatNumber(start, digits);
    const to = formatNumber(end, digits);
    if (from !== to) return `${from}–${to} мин`;
  }
  return `${formatNumber(start, 3)}–${formatNumber(end, 3)} мин`;
}
</script>

<template>
  <div class="trace-legend">
    <span><i class="legend-swatch first"></i> заявка I</span>
    <span><i class="legend-swatch second"></i> заявка II</span>
    <span><i class="legend-swatch free"></i> канал свободен</span>
  </div>

  <div class="trace-toolbar">
    <p class="trace-info">
      {{
        info ||
        "Наведите для состава каналов; выделите область мышью, чтобы приблизить."
      }}
    </p>
    <button v-if="zoom" class="btn-small" type="button" @click="zoom = null">
      Сбросить зум
    </button>
  </div>

  <div class="trace-scroll">
    <svg
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      role="img"
      aria-label="Расписание занятости двух каналов во времени"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @pointercancel="onPointerUp"
      @pointerleave="hovered = null"
    >
      <g>
        <text
          v-for="lane in lanes"
          :key="`label-${lane}`"
          class="lane-label"
          :x="PAD.left - 8"
          :y="laneTop(lane) + LANE_HEIGHT / 2 + 4"
          text-anchor="end"
        >
          Канал {{ lane + 1 }}
        </text>
      </g>

      <g class="trace-areas" :class="{ dimmed: hovered !== null }">
        <g v-for="lane in lanes" :key="`lane-${lane}`">
          <rect
            v-for="segment in segments"
            :key="`${lane}:${segment.key}`"
            :x="segment.x"
            :y="laneTop(lane)"
            :width="segment.width"
            :height="LANE_HEIGHT"
            :class="slotClass(segment.slots[lane])"
          />
        </g>
      </g>

      <g v-if="selection">
        <rect
          :x="x(selection.from)"
          :y="PAD.top"
          :width="Math.max(x(selection.to) - x(selection.from), 0)"
          :height="plotHeight"
          class="trace-selection"
        />
      </g>

      <g v-if="highlight">
        <rect
          :x="highlight.x"
          :y="PAD.top"
          :width="highlight.width"
          :height="plotHeight"
          class="trace-highlight-bg"
        />
        <rect
          v-for="lane in lanes"
          :key="`highlight-${lane}`"
          :x="highlight.x"
          :y="laneTop(lane)"
          :width="highlight.width"
          :height="LANE_HEIGHT"
          :class="slotClass(highlight.slots[lane])"
        />
        <line
          :x1="highlight.x"
          :x2="highlight.x"
          :y1="PAD.top"
          :y2="PAD.top + plotHeight"
          class="trace-cursor"
        />
      </g>

      <text class="trace-axis" :x="PAD.left" :y="HEIGHT - 8">
        {{ formatNumber(domain.start, 1) }}
      </text>
      <text
        class="trace-axis"
        :x="WIDTH - PAD.right"
        :y="HEIGHT - 8"
        text-anchor="end"
      >
        {{ formatNumber(domain.end, 1) }} мин
      </text>
    </svg>
  </div>
</template>
