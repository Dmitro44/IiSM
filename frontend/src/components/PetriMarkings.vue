<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { analyze, checkReachability, loadNets, netId } from "../services/petri";
import type {
  Analysis,
  Net,
  PathStep,
  ReachabilityResult,
} from "../services/petri";

const nets = ref<Net[]>([]);
const analysis = ref<Analysis | null>(null);
const target = ref<number[]>([]);
const result = ref<ReachabilityResult | null>(null);
const loading = ref(false);
const error = ref("");

const BOX_HEIGHT = 34;
const BOX_MIN_WIDTH = 64;

const selectedNet = computed({
  get: () => netId.value,
  set: (value: string) => {
    netId.value = value;
  },
});

const net = computed(
  () =>
    analysis.value?.net ??
    nets.value.find((item) => item.id === netId.value) ??
    null,
);

const markings = computed(() => analysis.value?.markings ?? []);

const canvas = computed(() => ({
  width: analysis.value?.graphWidth || 680,
  height: analysis.value?.graphHeight || 360,
}));

const pathSteps = computed<PathStep[]>(() =>
  result.value?.reachable ? (result.value.path ?? []) : [],
);

function sameTokens(first: number[], second: number[]): boolean {
  return (
    first.length === second.length &&
    first.every((value, index) => value === second[index])
  );
}

function indexOfMarking(tokens: number[]): number {
  const found = markings.value.find((marking) =>
    sameTokens(marking.tokens ?? [], tokens),
  );
  return found ? found.index : -1;
}

const pathIndexes = computed(
  () =>
    new Set(
      pathSteps.value.map((step) => indexOfMarking(step.marking ?? [])),
    ),
);

const pathEdges = computed(() => {
  const edges = new Set<string>();
  const steps = pathSteps.value;
  for (let index = 0; index + 1 < steps.length; index += 1) {
    const from = indexOfMarking(steps[index].marking ?? []);
    const to = indexOfMarking(steps[index + 1].marking ?? []);
    if (from >= 0 && to >= 0) {
      edges.add(`${from}:${to}`);
    }
  }
  return edges;
});

const initialTokens = computed(() =>
  (net.value?.places ?? []).map((place) => place.initial),
);

const nodes = computed(() =>
  markings.value.map((marking) => {
    const text = (marking.tokens ?? []).join(" ");
    return {
      index: marking.index,
      x: marking.x,
      y: marking.y,
      text,
      width: Math.max(BOX_MIN_WIDTH, text.length * 8 + 24),
      initial: sameTokens(marking.tokens ?? [], initialTokens.value),
      terminal: Boolean(marking.terminal),
      onPath: pathIndexes.value.has(marking.index),
    };
  }),
);

interface Edge {
  key: string;
  path: string;
  label: string;
  labelX: number;
  labelY: number;
  onPath: boolean;
}

interface Box {
  left: number;
  right: number;
  top: number;
  bottom: number;
}

interface Route {
  path: string;
  labelX: number;
  labelY: number;
}

// Отступ от габарита рамки вдоль направления стрелки.
function boxGap(node: { width: number }, ux: number, uy: number): number {
  const halfWidth = node.width / 2 + 5;
  const halfHeight = BOX_HEIGHT / 2 + 5;
  const byX = Math.abs(ux) < 1e-6 ? Infinity : halfWidth / Math.abs(ux);
  const byY = Math.abs(uy) < 1e-6 ? Infinity : halfHeight / Math.abs(uy);
  return Math.min(byX, byY);
}

function boxOf(node: { x: number; y: number; width: number }): Box {
  return {
    left: node.x - node.width / 2,
    right: node.x + node.width / 2,
    top: node.y - BOX_HEIGHT / 2,
    bottom: node.y + BOX_HEIGHT / 2,
  };
}

// Дуга не должна проходить сквозь чужую маркировку.
function crossesBox(
  box: Box,
  from: { x: number; y: number },
  to: { x: number; y: number },
): boolean {
  for (let step = 1; step < 24; step += 1) {
    const t = step / 24;
    const x = from.x + (to.x - from.x) * t;
    const y = from.y + (to.y - from.y) * t;
    if (
      x > box.left - 6 &&
      x < box.right + 6 &&
      y > box.top - 6 &&
      y < box.bottom + 6
    ) {
      return true;
    }
  }
  return false;
}

function straightRoute(
  from: { x: number; y: number; width: number },
  to: { x: number; y: number; width: number },
  shift: number,
): Route {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const length = Math.hypot(dx, dy) || 1;
  const ux = dx / length;
  const uy = dy / length;
  const offsetX = -uy * shift;
  const offsetY = ux * shift;
  const start = boxGap(from, ux, uy);
  const end = boxGap(to, ux, uy);
  return {
    path:
      `M ${from.x + ux * start + offsetX} ${from.y + uy * start + offsetY}` +
      ` L ${to.x - ux * end + offsetX} ${to.y - uy * end + offsetY}`,
    labelX: (from.x + to.x) / 2 - uy * 11 + offsetX,
    labelY: (from.y + to.y) / 2 + ux * 11 + offsetY,
  };
}

// Точка выхода из рамки в сторону обхода: если колонка занята соседней
// маркировкой, выходим вбок и уже оттуда спускаемся к линии обхода.
function exitPoint(
  node: { x: number; y: number; width: number },
  lane: number,
  others: { x: number; y: number; width: number }[],
  dir: number,
): { x: number; y: number } {
  const busy = others.some((other) =>
    crossesBox(boxOf(other), { x: node.x, y: node.y }, { x: node.x, y: lane }),
  );
  if (!busy) {
    const y = node.y + (lane < node.y ? -1 : 1) * (BOX_HEIGHT / 2 + 3);
    return { x: node.x, y };
  }
  return { x: node.x + dir * (node.width / 2 + 3), y: node.y };
}

// Обход: выходим из рамки вверх или вниз по свободной стороне, идём поперёк
// и заходим в цель.
function detourRoute(
  from: { x: number; y: number; width: number; initial: boolean; terminal: boolean },
  to: { x: number; y: number; width: number; initial: boolean; terminal: boolean },
  others: { x: number; y: number; width: number }[],
): Route {
  const minX = Math.min(from.x, to.x);
  const maxX = Math.max(from.x, to.x);
  const band = [from, to, ...others]
    .filter((node) => node.x + node.width / 2 > minX && node.x - node.width / 2 < maxX)
    .map(boxOf);
  const middle = (from.y + to.y) / 2;
  const up = Math.min(...band.map((box) => box.top)) - 14;
  const down = Math.max(...band.map((box) => box.bottom)) + 14;
  // Над начальной маркировкой висит подпись «начальная», под тупиком — «тупик»:
  // обход с этой стороны прошёл бы сквозь подпись.
  const upCost = middle - up + (from.initial || to.initial ? 1000 : 0);
  const downCost = down - middle + (from.terminal || to.terminal ? 1000 : 0);
  const lane = upCost < downCost ? up : down;
  const startY =
    lane < from.y ? from.y - BOX_HEIGHT / 2 - 3 : from.y + BOX_HEIGHT / 2 + 3;
  const endY =
    lane < to.y ? to.y - BOX_HEIGHT / 2 - 3 : to.y + BOX_HEIGHT / 2 + 3;
  const dir = to.x >= from.x ? 1 : -1;
  const start = exitPoint(from, lane, others, dir);
  const end = exitPoint(to, lane, others, -dir);
  return {
    path:
      `M ${start.x} ${start.y} L ${start.x} ${lane}` +
      ` L ${end.x} ${lane} L ${end.x} ${end.y}`,
    labelX: (from.x + to.x) / 2,
    labelY: lane + (lane < middle ? -8 : 14),
  };
}

const edges = computed<Edge[]>(() => {
  const byIndex = new Map(nodes.value.map((node) => [node.index, node]));
  const all = analysis.value?.edges ?? [];
  const pairs = new Set(all.map((edge) => `${edge.from}:${edge.to}`));

  return all.flatMap((edge) => {
    const from = byIndex.get(edge.from);
    const to = byIndex.get(edge.to);
    if (!from || !to) {
      return [];
    }
    const others = nodes.value.filter(
      (node) => node.index !== edge.from && node.index !== edge.to,
    );
    const blocked = others.some((node) => crossesBox(boxOf(node), from, to));
    const route = blocked
      ? detourRoute(from, to, others)
      : straightRoute(from, to, pairs.has(`${edge.to}:${edge.from}`) ? 8 : 0);
    return [
      {
        key: `${edge.from}-${edge.to}-${edge.transition}`,
        label: edge.transition,
        onPath: pathEdges.value.has(`${edge.from}:${edge.to}`),
        ...route,
      },
    ];
  });
});

const firingSequence = computed(() =>
  pathSteps.value
    .map((step) => step.transition)
    .filter(Boolean)
    .join(" → "),
);

function defaultTarget(current: Net): number[] {
  if (current.id === "fig1a") {
    return [0, 1, 0, 0, 1];
  }
  return (current.places ?? []).map((place) => place.initial);
}

function fillTarget() {
  if (net.value) {
    target.value = defaultTarget(net.value);
  }
}

async function reload() {
  error.value = "";
  try {
    analysis.value = await analyze();
    fillTarget();
  } catch (err) {
    analysis.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  }
}

async function check() {
  error.value = "";
  loading.value = true;
  try {
    result.value = await checkReachability(target.value.map(Number));
  } catch (err) {
    result.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  try {
    nets.value = (await loadNets()) ?? [];
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  }
  await reload();
});

watch(netId, async () => {
  result.value = null;
  await reload();
});
</script>

<template>
  <section class="panel">
    <header class="panel-header">
      <h2>Граф маркировок</h2>
      <p>
        Все маркировки, достижимые из начальной, и переходы между ними. Тупик
        означает, что ни один переход не разрешён.
      </p>
    </header>

    <div class="controls-grid">
      <label class="field">
        <span>Сеть</span>
        <select v-model="selectedNet">
          <option v-for="item in nets" :key="item.id" :value="item.id">
            {{ item.title }}
          </option>
        </select>
      </label>
    </div>

    <p v-if="error" class="error">{{ error }}</p>

    <div v-if="net" class="graph-scroll">
      <svg
        :viewBox="`0 0 ${canvas.width} ${canvas.height}`"
        role="img"
        aria-label="Граф маркировок"
      >
        <defs>
          <marker
            id="marking-arrow"
            viewBox="0 0 10 10"
            refX="9.5"
            refY="5"
            markerWidth="8"
            markerHeight="8"
            markerUnits="userSpaceOnUse"
            orient="auto"
          >
            <path d="M1 1 L9.5 5 L1 9 Z" fill="rgba(255, 255, 255, 0.35)" />
          </marker>
          <marker
            id="marking-arrow-path"
            viewBox="0 0 10 10"
            refX="9.5"
            refY="5"
            markerWidth="8"
            markerHeight="8"
            markerUnits="userSpaceOnUse"
            orient="auto"
          >
            <path d="M1 1 L9.5 5 L1 9 Z" fill="#b5bd68" />
          </marker>
        </defs>

        <path
          v-for="edge in edges"
          :key="edge.key"
          :d="edge.path"
          fill="none"
          class="marking-edge"
          :class="{ 'on-path': edge.onPath }"
          :marker-end="
            edge.onPath
              ? 'url(#marking-arrow-path)'
              : 'url(#marking-arrow)'
          "
        />

        <text
          v-for="edge in edges"
          :key="`label-${edge.key}`"
          :x="edge.labelX"
          :y="edge.labelY"
          class="marking-edge-label"
          text-anchor="middle"
        >
          {{ edge.label }}
        </text>

        <g v-for="node in nodes" :key="node.index">
          <rect
            :x="node.x - node.width / 2"
            :y="node.y - BOX_HEIGHT / 2"
            :width="node.width"
            :height="BOX_HEIGHT"
            rx="10"
            class="marking-node"
            :class="{
              terminal: node.terminal,
              initial: node.initial,
              'on-path': node.onPath,
            }"
          />
          <text
            :x="node.x"
            :y="node.y + 4.5"
            class="graph-node-label"
            text-anchor="middle"
          >
            {{ node.text }}
          </text>
          <text
            v-if="node.initial"
            :x="node.x"
            :y="node.y - BOX_HEIGHT / 2 - 7"
            class="marking-tag"
            text-anchor="middle"
          >
            начальная
          </text>
          <text
            v-if="node.terminal"
            :x="node.x"
            :y="node.y + BOX_HEIGHT / 2 + 14"
            class="marking-tag terminal"
            text-anchor="middle"
          >
            тупик
          </text>
        </g>
      </svg>
    </div>

    <article class="result-card">
      <h3>Целевая маркировка</h3>
      <div class="target-grid">
        <label
          v-for="(place, index) in net?.places ?? []"
          :key="place.id"
          class="field"
        >
          <span>{{ place.label || place.id }}</span>
          <input
            v-model.number="target[index]"
            type="number"
            min="0"
            step="1"
          />
        </label>
      </div>

      <div class="target-actions">
        <button class="btn" :disabled="loading" @click="check">
          {{ loading ? "Проверка..." : "Проверить" }}
        </button>
      </div>

      <template v-if="result">
        <p class="result-note">{{ result.message }}</p>
        <p v-if="firingSequence" class="result-note">
          Последовательность срабатываний:
          <strong>{{ firingSequence }}</strong>
        </p>
      </template>
    </article>
  </section>
</template>

<style scoped>
.marking-node {
  fill: rgba(255, 255, 255, 0.04);
  stroke: rgba(255, 255, 255, 0.25);
  stroke-width: 1.4;
}

.marking-node.initial {
  stroke: #b5bd68;
  stroke-width: 1.8;
}

.marking-node.terminal {
  stroke: #ff8d9d;
}

.marking-node.on-path {
  fill: rgba(181, 189, 104, 0.18);
  stroke: #b5bd68;
  stroke-width: 2;
}

.marking-edge {
  stroke: rgba(255, 255, 255, 0.3);
  stroke-width: 1.4;
}

.marking-edge.on-path {
  stroke: #b5bd68;
  stroke-width: 2;
}

.marking-edge-label {
  fill: #a3ab91;
  font-size: 11px;
  font-weight: 600;
}

.marking-tag {
  fill: #b5bd68;
  font-size: 10px;
  letter-spacing: 0.04em;
}

.marking-tag.terminal {
  fill: #ff8d9d;
}

.target-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(90px, 1fr));
  gap: 0.6rem;
}

.target-actions {
  margin-top: 0.9rem;
}
</style>
