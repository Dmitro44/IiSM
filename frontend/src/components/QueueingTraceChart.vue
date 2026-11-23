<script setup lang="ts">
import { computed, ref } from "vue";
import type { TracePoint } from "../services/queueingService";
import { formatNumber } from "../utils/format";

const props = defineProps<{ trace: TracePoint[] }>();

const WIDTH = 640;
const HEIGHT = 210;
const PAD = { left: 32, right: 12, top: 10, bottom: 24 };
const plotWidth = WIDTH - PAD.left - PAD.right;
const plotHeight = HEIGHT - PAD.top - PAD.bottom;

const lastTime = computed(() => props.trace.at(-1)?.time ?? 0);
const maxLevel = computed(() =>
  Math.max(2, ...props.trace.map((point) => point.first + point.second)),
);
const levels = computed(() =>
  Array.from({ length: maxLevel.value + 1 }, (_, level) => level),
);

function x(time: number): number {
  return PAD.left + (lastTime.value > 0 ? (time / lastTime.value) * plotWidth : 0);
}

function y(level: number): number {
  return PAD.top + plotHeight - (level / maxLevel.value) * plotHeight;
}

// Между соседними событиями состояние не меняется, поэтому шаг рисуется
// горизонтально, а смена значения — вертикально.
function stepArea(
  top: (point: TracePoint) => number,
  bottom: (point: TracePoint) => number,
): string {
  const points = props.trace;
  if (points.length < 2) return "";

  const d = [`M${x(points[0].time)},${y(top(points[0]))}`];
  for (let i = 0; i < points.length - 1; i++) {
    const nextX = x(points[i + 1].time);
    d.push(`L${nextX},${y(top(points[i]))}`, `L${nextX},${y(top(points[i + 1]))}`);
  }
  for (let i = points.length - 2; i >= 0; i--) {
    const nextX = x(points[i + 1].time);
    const prevX = x(points[i].time);
    d.push(`L${nextX},${y(bottom(points[i]))}`, `L${prevX},${y(bottom(points[i]))}`);
  }
  d.push("Z");
  return d.join(" ");
}

const firstArea = computed(() => stepArea((p) => p.first, () => 0));
const secondArea = computed(() => stepArea((p) => p.first + p.second, (p) => p.first));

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

const highlight = computed(() => {
  if (hovered.value === null) return null;
  const point = props.trace[hovered.value];
  const next = props.trace[hovered.value + 1];
  if (!point || !next) return null;

  const left = x(point.time);
  return {
    x: left,
    width: x(next.time) - left,
    firstY: y(point.first),
    firstHeight: y(0) - y(point.first),
    secondY: y(point.first + point.second),
    secondHeight: y(point.first) - y(point.first + point.second),
  };
});

const info = computed(() => {
  if (hovered.value === null) return "";
  const point = props.trace[hovered.value];
  const next = props.trace[hovered.value + 1];
  if (!point || !next) return "";
  return `t = ${intervalLabel(point.time, next.time)} · заявки I: ${point.first} · заявки II: ${point.second}`;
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
    <span><i class="legend-swatch first"></i> заявки I</span>
    <span><i class="legend-swatch second"></i> заявки II</span>
  </div>

  <p class="trace-info">
    {{ info || "Наведите на график, чтобы увидеть момент времени и состав системы." }}
  </p>

  <div class="trace-scroll">
    <svg
      viewBox="0 0 640 210"
      role="img"
      aria-label="Число заявок в системе во времени"
      @mousemove="onMove"
      @mouseleave="hovered = null"
    >
      <g>
        <line
          v-for="level in levels"
          :key="level"
          class="trace-tick"
          :x1="PAD.left"
          :x2="WIDTH - PAD.right"
          :y1="y(level)"
          :y2="y(level)"
        />
        <text
          v-for="level in levels"
          :key="`label-${level}`"
          class="trace-axis"
          :x="PAD.left - 6"
          :y="y(level) + 3"
          text-anchor="end"
        >
          {{ level }}
        </text>
      </g>

      <g class="trace-areas" :class="{ dimmed: highlight !== null }">
        <path :d="secondArea" class="trace-second" />
        <path :d="firstArea" class="trace-first" />
      </g>

      <g v-if="highlight">
        <rect
          :x="highlight.x"
          :y="PAD.top"
          :width="highlight.width"
          :height="plotHeight"
          class="trace-highlight-bg"
        />
        <line
          :x1="highlight.x"
          :x2="highlight.x"
          :y1="PAD.top"
          :y2="PAD.top + plotHeight"
          class="trace-cursor"
        />
        <rect
          :x="highlight.x"
          :y="highlight.secondY"
          :width="highlight.width"
          :height="highlight.secondHeight"
          class="trace-second"
        />
        <rect
          :x="highlight.x"
          :y="highlight.firstY"
          :width="highlight.width"
          :height="highlight.firstHeight"
          class="trace-first"
        />
      </g>

      <text class="trace-axis" :x="PAD.left" :y="HEIGHT - 6">0</text>
      <text
        class="trace-axis"
        :x="WIDTH - PAD.right"
        :y="HEIGHT - 6"
        text-anchor="end"
      >
        {{ formatNumber(lastTime, 1) }} мин
      </text>
    </svg>
  </div>
</template>
