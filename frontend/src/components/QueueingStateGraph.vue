<script setup lang="ts">
import { computed } from "vue";
import type {
  StateProbability,
  Transition,
} from "../services/queueingService";
import { formatNumber } from "../utils/format";

const props = defineProps<{
  states: StateProbability[];
  transitions: Transition[];
}>();

const NODE_RADIUS = 30;

const COLORS: Record<string, string> = {
  arrivalFirst: "#b5bd68",
  arrivalSecond: "#8ab4f8",
  service: "#a3ab91",
  preempt: "#ff8d9d",
};

const LEGEND = [
  { kind: "arrivalFirst", text: "приход I", dashed: false },
  { kind: "arrivalSecond", text: "приход II", dashed: false },
  { kind: "service", text: "окончание обслуживания", dashed: false },
  { kind: "preempt", text: "вытеснение II заявкой I", dashed: true },
];

// Фиксированная раскладка: координата центра узла для пары (r, j).
const POSITIONS: Record<string, [number, number]> = {
  "0,0": [350, 60],
  "0,1": [190, 170],
  "1,0": [510, 170],
  "0,2": [70, 300],
  "1,1": [350, 300],
  "2,0": [630, 300],
};

function positionOf(first: number, second: number): [number, number] {
  return POSITIONS[`${first},${second}`] ?? [350, 200];
}

const nodes = computed(() =>
  props.states.map((state, index) => {
    const [x, y] = positionOf(state.first, state.second);
    return { index, x, y, label: `(${state.first}, ${state.second})` };
  }),
);

interface Edge {
  key: string;
  x1: number;
  y1: number;
  x2: number;
  y2: number;
  label: string;
  labelX: number;
  labelY: number;
  color: string;
  marker: string;
  dashed: boolean;
}

const edges = computed<Edge[]>(() => {
  const byIndex = new Map(nodes.value.map((node) => [node.index, node]));
  const pairs = new Set(props.transitions.map((t) => `${t.from}:${t.to}`));

  return props.transitions.flatMap((transition) => {
    const source = byIndex.get(transition.from);
    const target = byIndex.get(transition.to);
    if (!source || !target) {
      return [];
    }
    const dx = target.x - source.x;
    const dy = target.y - source.y;
    const length = Math.hypot(dx, dy);
    if (length === 0) {
      return [];
    }
    const ux = dx / length;
    const uy = dy / length;
    // Парные переходы А→Б и Б→А разводим по нормали в противоположные
    // стороны, иначе обе стрелки ложатся на одну линию.
    const shift = pairs.has(`${transition.to}:${transition.from}`) ? 7 : 0;
    const offsetX = -uy * shift;
    const offsetY = ux * shift;
    const color = COLORS[transition.kind] ?? COLORS.service;
    const ratio = 0.58;

    return [
      {
        key: `${transition.from}-${transition.to}-${transition.kind}`,
        x1: source.x + ux * NODE_RADIUS + offsetX,
        y1: source.y + uy * NODE_RADIUS + offsetY,
        x2: target.x - ux * NODE_RADIUS + offsetX,
        y2: target.y - uy * NODE_RADIUS + offsetY,
        label: formatNumber(transition.rate, 2),
        labelX: source.x + dx * ratio + offsetX - uy * 12,
        labelY: source.y + dy * ratio + offsetY + ux * 12,
        color,
        marker: `queueing-arrow-${transition.kind}`,
        dashed: transition.kind === "preempt",
      },
    ];
  });
});
</script>

<template>
  <div class="graph-scroll">
    <svg viewBox="0 0 700 400" role="img" aria-label="Размеченный граф состояний">
      <defs>
        <marker
          v-for="legend in LEGEND"
          :id="`queueing-arrow-${legend.kind}`"
          :key="legend.kind"
          viewBox="0 0 10 10"
          refX="9.5"
          refY="5"
          markerWidth="9"
          markerHeight="9"
          markerUnits="userSpaceOnUse"
          orient="auto"
        >
          <path d="M1 1 L9.5 5 L1 9 Z" :fill="COLORS[legend.kind]" />
        </marker>
      </defs>

      <g>
        <line
          v-for="edge in edges"
          :key="edge.key"
          :x1="edge.x1"
          :y1="edge.y1"
          :x2="edge.x2"
          :y2="edge.y2"
          :stroke="edge.color"
          :stroke-dasharray="edge.dashed ? '5 4' : undefined"
          :marker-end="`url(#${edge.marker})`"
          stroke-width="1.6"
        />
      </g>

      <g>
        <text
          v-for="edge in edges"
          :key="`label-${edge.key}`"
          :x="edge.labelX"
          :y="edge.labelY"
          :fill="edge.color"
          class="graph-edge-label"
          text-anchor="middle"
        >
          {{ edge.label }}
        </text>
      </g>

      <g>
        <g v-for="node in nodes" :key="node.index">
          <circle
            :cx="node.x"
            :cy="node.y"
            :r="NODE_RADIUS"
            class="graph-node"
          />
          <text
            :x="node.x"
            :y="node.y + 4.5"
            class="graph-node-label"
            text-anchor="middle"
          >
            {{ node.label }}
          </text>
        </g>
      </g>
    </svg>
  </div>

  <ul class="graph-legend">
    <li v-for="legend in LEGEND" :key="legend.kind">
      <span
        class="graph-legend-line"
        :class="{ dashed: legend.dashed }"
        :style="{ color: COLORS[legend.kind] }"
      />
      {{ legend.text }}
    </li>
  </ul>
</template>
