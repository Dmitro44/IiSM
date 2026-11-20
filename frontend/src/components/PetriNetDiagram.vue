<script setup lang="ts">
import { computed } from "vue";
import type { Net } from "../services/petri";

const props = defineProps<{
  net: Net;
  tokens: number[];
  enabled: string[];
  active?: string;
}>();

const emit = defineEmits<{ (event: "fire", transition: string): void }>();

const PLACE_RADIUS = 18;
const BAR_HALF = 22;
const BAR_TRIM = 4;

const COLORS = {
  arc: "rgba(255, 255, 255, 0.38)",
  weight: "#a3ab91",
  token: "#e7e9d8",
};

interface Point {
  x: number;
  y: number;
}

interface DrawnArc {
  key: string;
  points: string;
  weight: number;
  labelX: number;
  labelY: number;
}

const centres = computed(() => {
  const map = new Map<string, Point>();
  for (const place of props.net.places ?? []) {
    map.set(place.id, { x: place.x, y: place.y });
  }
  for (const transition of props.net.transitions ?? []) {
    map.set(transition.id, { x: transition.x, y: transition.y });
  }
  return map;
});

const placeIds = computed(
  () => new Set((props.net.places ?? []).map((place) => place.id)),
);

// Бар перехода ставится поперёк потока: учитываем, откуда дуги приходят и куда уходят.
function flowFrom(id: string, centre: Point): Point {
  let inX = 0;
  let inY = 0;
  let inCount = 0;
  let outX = 0;
  let outY = 0;
  let outCount = 0;
  for (const arc of props.net.arcs ?? []) {
    if (arc.from !== id && arc.to !== id) {
      continue;
    }
    const other = centres.value.get(arc.from === id ? arc.to : arc.from);
    if (!other) {
      continue;
    }
    const x = other.x - centre.x;
    const y = other.y - centre.y;
    const length = Math.hypot(x, y);
    if (length === 0) {
      continue;
    }
    if (arc.to === id) {
      inX += x / length;
      inY += y / length;
      inCount += 1;
    } else {
      outX += x / length;
      outY += y / length;
      outCount += 1;
    }
  }

  let dx = 0;
  let dy = 0;
  if (inCount && outCount) {
    dx = outX / outCount - inX / inCount;
    dy = outY / outCount - inY / inCount;
  } else if (outCount) {
    dx = outX / outCount;
    dy = outY / outCount;
  } else if (inCount) {
    dx = -inX / inCount;
    dy = -inY / inCount;
  }

  // Раскладка сетей осевая, поэтому бар держим строго горизонтальным или
  // строго вертикальным.
  if (Math.abs(dx) < 1e-6 && Math.abs(dy) < 1e-6) {
    return { x: 1, y: 0 };
  }
  return Math.abs(dx) >= Math.abs(dy)
    ? { x: Math.sign(dx), y: 0 }
    : { x: 0, y: Math.sign(dy) };
}

// Сдвигает точку к соседней на by пикселей — так дуга не залезает под кружок.
function shorten(from: Point, to: Point, by: number): Point {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const length = Math.hypot(dx, dy) || 1;
  return { x: from.x + (dx / length) * by, y: from.y + (dy / length) * by };
}

const arcs = computed<DrawnArc[]>(() =>
  (props.net.arcs ?? []).flatMap((arc) => {
    const from = centres.value.get(arc.from);
    const to = centres.value.get(arc.to);
    if (!from || !to) {
      return [];
    }
    const bends = (arc.points ?? []).map((point) => ({ x: point.x, y: point.y }));
    const startTrim = placeIds.value.has(arc.from) ? PLACE_RADIUS : BAR_TRIM;
    const endTrim = placeIds.value.has(arc.to) ? PLACE_RADIUS : BAR_TRIM;
    const route = [
      shorten(from, bends[0] ?? to, startTrim),
      ...bends,
      shorten(to, bends[bends.length - 1] ?? from, endTrim),
    ];

    const middle = Math.floor((route.length - 1) / 2);
    const a = route[middle];
    const b = route[middle + 1];
    const length = Math.hypot(b.x - a.x, b.y - a.y) || 1;
    return [
      {
        key: `${arc.from}-${arc.to}`,
        points: route.map((point) => `${point.x},${point.y}`).join(" "),
        weight: arc.weight > 1 ? arc.weight : 0,
        labelX: (a.x + b.x) / 2 - ((b.y - a.y) / length) * 12,
        labelY: (a.y + b.y) / 2 + ((b.x - a.x) / length) * 12,
      },
    ];
  }),
);

const weightedArcs = computed(() => arcs.value.filter((arc) => arc.weight > 0));

const places = computed(() =>
  (props.net.places ?? []).map((place, index) => ({
    id: place.id,
    label: place.label || place.id,
    x: place.x,
    y: place.y,
    tokens: props.tokens[index] ?? 0,
  })),
);

const transitions = computed(() =>
  (props.net.transitions ?? []).map((transition) => {
    const centre = centres.value.get(transition.id) ?? { x: 0, y: 0 };
    const flow = flowFrom(transition.id, centre);
    const px = -flow.y;
    const py = flow.x;
    return {
      id: transition.id,
      label: transition.label || transition.id,
      enabled: props.enabled.includes(transition.id),
      active: props.active === transition.id,
      x1: centre.x - px * BAR_HALF,
      y1: centre.y - py * BAR_HALF,
      x2: centre.x + px * BAR_HALF,
      y2: centre.y + py * BAR_HALF,
      labelX: centre.x + px * (BAR_HALF + 12) + flow.x * 11,
      labelY: centre.y + py * (BAR_HALF + 12) + flow.y * 11 + 4,
    };
  }),
);

function tokenDots(count: number): Point[] {
  if (count <= 0 || count > 4) {
    return [];
  }
  if (count === 1) {
    return [{ x: 0, y: 0 }];
  }
  if (count === 2) {
    return [
      { x: -5, y: 0 },
      { x: 5, y: 0 },
    ];
  }
  if (count === 3) {
    return [
      { x: 0, y: -5 },
      { x: -5, y: 4 },
      { x: 5, y: 4 },
    ];
  }
  return [
    { x: -5, y: -5 },
    { x: 5, y: -5 },
    { x: -5, y: 5 },
    { x: 5, y: 5 },
  ];
}

function fire(transition: { id: string; enabled: boolean }) {
  if (transition.enabled) {
    emit("fire", transition.id);
  }
}
</script>

<template>
  <div class="graph-scroll">
    <svg
      :viewBox="`0 0 ${net.width || 700} ${net.height || 400}`"
      role="img"
      aria-label="Сеть Петри"
    >
      <defs>
        <marker
          id="petri-arrow"
          viewBox="0 0 10 10"
          refX="9.5"
          refY="5"
          markerWidth="9"
          markerHeight="9"
          markerUnits="userSpaceOnUse"
          orient="auto"
        >
          <path d="M1 1 L9.5 5 L1 9 Z" :fill="COLORS.arc" />
        </marker>
      </defs>

      <polyline
        v-for="arc in arcs"
        :key="arc.key"
        :points="arc.points"
        fill="none"
        :stroke="COLORS.arc"
        stroke-width="1.6"
        marker-end="url(#petri-arrow)"
      />

      <text
        v-for="arc in weightedArcs"
        :key="`weight-${arc.key}`"
        :x="arc.labelX"
        :y="arc.labelY"
        :fill="COLORS.weight"
        class="arc-weight"
        text-anchor="middle"
      >
        {{ arc.weight }}
      </text>

      <g v-for="place in places" :key="place.id">
        <circle
          :cx="place.x"
          :cy="place.y"
          :r="PLACE_RADIUS"
          class="graph-node"
        />
        <text
          :x="place.x"
          :y="place.y - PLACE_RADIUS - 8"
          class="graph-node-label"
          text-anchor="middle"
        >
          {{ place.label }}
        </text>
        <text
          v-if="place.tokens > 4"
          :x="place.x"
          :y="place.y + 5"
          class="graph-node-label"
          text-anchor="middle"
        >
          ×{{ place.tokens }}
        </text>
        <circle
          v-for="(dot, index) in tokenDots(place.tokens)"
          :key="index"
          :cx="place.x + dot.x"
          :cy="place.y + dot.y"
          r="3.6"
          :fill="COLORS.token"
        />
      </g>

      <g
        v-for="transition in transitions"
        :key="transition.id"
        class="petri-transition"
        :class="{ clickable: transition.enabled }"
        @click="fire(transition)"
      >
        <line
          v-if="transition.enabled"
          :x1="transition.x1"
          :y1="transition.y1"
          :x2="transition.x2"
          :y2="transition.y2"
          class="petri-hit"
        />
        <line
          :x1="transition.x1"
          :y1="transition.y1"
          :x2="transition.x2"
          :y2="transition.y2"
          class="petri-bar"
          :class="{ enabled: transition.enabled, active: transition.active }"
        />
        <text
          :x="transition.labelX"
          :y="transition.labelY"
          class="graph-node-label"
          text-anchor="middle"
        >
          {{ transition.label }}
        </text>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.arc-weight {
  font-size: 11px;
  font-weight: 600;
}

.petri-bar {
  stroke: rgba(255, 255, 255, 0.5);
  stroke-width: 7;
  stroke-linecap: round;
  transition: stroke 0.2s ease;
}

.petri-bar.enabled {
  stroke: #b5bd68;
}

.petri-bar.active {
  stroke: #8ab4f8;
  animation: petri-fire 0.6s ease-out;
}

.petri-hit {
  stroke: transparent;
  stroke-width: 22;
  pointer-events: stroke;
  cursor: pointer;
}

.petri-transition.clickable:hover .petri-bar {
  stroke: #e8ecc9;
}

@keyframes petri-fire {
  from {
    stroke-width: 14;
  }
  to {
    stroke-width: 7;
  }
}

@media (prefers-reduced-motion: reduce) {
  .petri-bar.active {
    animation: none;
  }
}
</style>
