<script setup lang="ts">
import { computed, ref } from "vue";
import type { TracePoint } from "../services/queueingService";
import { formatNumber } from "../utils/format";

const props = defineProps<{ trace: TracePoint[] }>();

const WIDTH = 640;
const LANE_HEIGHT = 64;
const LANE_GAP = 12;
const PAD = { left: 62, right: 12, top: 16, bottom: 32 };
const HEIGHT = PAD.top + 2 * LANE_HEIGHT + LANE_GAP + PAD.bottom;
const plotWidth = WIDTH - PAD.left - PAD.right;

const lanes = [0, 1];

const lastTime = computed(() => props.trace.at(-1)?.time ?? 0);

function x(time: number): number {
  return PAD.left + (lastTime.value > 0 ? (time / lastTime.value) * plotWidth : 0);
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
  key: string;
  x: number;
  width: number;
  slots: number[];
  time: number;
  nextTime: number;
};

// Между соседними событиями состояние не меняется, поэтому отрезок — это
// прямоугольник во всю ширину интервала на каждой из двух дорожек.
const segments = computed<Segment[]>(() =>
  props.trace.slice(0, -1).map((point, index) => {
    const next = props.trace[index + 1];
    const left = x(point.time);
    return {
      key: `${index}:${point.time}`,
      x: left,
      width: Math.max(x(next.time) - left, 0),
      slots: [point.slots?.[0] ?? 0, point.slots?.[1] ?? 0],
      time: point.time,
      nextTime: next.time,
    };
  }),
);

const hovered = ref<number | null>(null);

function segmentIndexAt(px: number): number | null {
  const points = props.trace;
  if (points.length < 2 || lastTime.value <= 0) return null;
  if (px < PAD.left || px > WIDTH - PAD.right) return null;

  const time = ((px - PAD.left) / plotWidth) * lastTime.value;
  let index = 0;
  for (let i = 0; i < points.length - 1; i++) {
    if (points[i].time > time) break;
    index = i;
  }
  return index;
}

function onMove(event: MouseEvent) {
  const svg = event.currentTarget as SVGSVGElement;
  const rect = svg.getBoundingClientRect();
  if (rect.width === 0) return;
  hovered.value = segmentIndexAt(((event.clientX - rect.left) / rect.width) * WIDTH);
}

const highlight = computed(() =>
  hovered.value === null ? null : (segments.value[hovered.value] ?? null),
);

const info = computed(() => {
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

  <p class="trace-info">
    {{
      info || "Наведите на график, чтобы увидеть время и занятость каналов."
    }}
  </p>

  <div class="trace-scroll">
    <svg
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      role="img"
      aria-label="Расписание занятости двух каналов во времени"
      @mousemove="onMove"
      @mouseleave="hovered = null"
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

      <g v-if="highlight">
        <rect
          :x="highlight.x"
          :y="PAD.top"
          :width="highlight.width"
          :height="2 * LANE_HEIGHT + LANE_GAP"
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
          :y2="PAD.top + 2 * LANE_HEIGHT + LANE_GAP"
          class="trace-cursor"
        />
      </g>

      <text class="trace-axis" :x="PAD.left" :y="HEIGHT - 8">0</text>
      <text
        class="trace-axis"
        :x="WIDTH - PAD.right"
        :y="HEIGHT - 8"
        text-anchor="end"
      >
        {{ formatNumber(lastTime, 1) }} мин
      </text>
    </svg>
  </div>
</template>
