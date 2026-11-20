<script setup lang="ts">
import {
  computed,
  onBeforeUnmount,
  onDeactivated,
  onMounted,
  ref,
  watch,
} from "vue";
import PetriNetDiagram from "./PetriNetDiagram.vue";
import { analyze, loadNets, netId, rates } from "../services/petri";
import type { Analysis, Net } from "../services/petri";
import { formatCount } from "../utils/format";

const nets = ref<Net[]>([]);
const analysis = ref<Analysis | null>(null);
const markingIndex = ref(0);
const counts = ref<Record<string, number>>({});
const running = ref(false);
const active = ref("");
const error = ref("");

let timer: number | undefined;
let activeTimer: number | undefined;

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

const marking = computed(
  () => analysis.value?.markings?.[markingIndex.value] ?? null,
);
const tokens = computed(() => marking.value?.tokens ?? []);
const enabled = computed(() => marking.value?.enabled ?? []);
const deadlock = computed(
  () => Boolean(analysis.value) && !enabled.value.length,
);
const markingLabel = computed(() => `M = (${tokens.value.join(", ")})`);

const transitionRows = computed(() =>
  (net.value?.transitions ?? []).map((transition) => ({
    id: transition.id,
    label: transition.label || transition.id,
    count: counts.value[transition.id] ?? 0,
  })),
);

function rateOf(id: string): number {
  const index = (net.value?.transitions ?? []).findIndex(
    (transition) => transition.id === id,
  );
  const rate = index >= 0 ? rates.value[index] : 0;
  return rate > 0 ? rate : 1;
}

function pickEnabled(): string | null {
  const ids = enabled.value;
  if (!ids.length) {
    return null;
  }
  const weights = ids.map(rateOf);
  let rest = Math.random() * weights.reduce((sum, weight) => sum + weight, 0);
  for (let index = 0; index < ids.length; index += 1) {
    rest -= weights[index];
    if (rest <= 0) {
      return ids[index];
    }
  }
  return ids[ids.length - 1];
}

function fire(transition: string) {
  const current = marking.value;
  if (!current || !current.enabled?.includes(transition)) {
    return;
  }
  const edge = (analysis.value?.edges ?? []).find(
    (item) => item.from === current.index && item.transition === transition,
  );
  if (!edge) {
    return;
  }
  counts.value[transition] = (counts.value[transition] ?? 0) + 1;
  markingIndex.value = edge.to;
  window.clearTimeout(activeTimer);
  active.value = transition;
  activeTimer = window.setTimeout(() => {
    active.value = "";
  }, 500);
  if (!(marking.value?.enabled ?? []).length) {
    pause();
  }
}

function step() {
  const transition = pickEnabled();
  if (transition) {
    fire(transition);
  }
}

function play() {
  if (running.value || !enabled.value.length) {
    return;
  }
  running.value = true;
  timer = window.setInterval(step, 600);
}

function pause() {
  running.value = false;
  if (timer !== undefined) {
    window.clearInterval(timer);
    timer = undefined;
  }
}

function toggle() {
  if (running.value) {
    pause();
  } else {
    play();
  }
}

function reset() {
  pause();
  window.clearTimeout(activeTimer);
  markingIndex.value = 0;
  counts.value = {};
  active.value = "";
}

async function reload() {
  error.value = "";
  try {
    analysis.value = await analyze();
  } catch (err) {
    analysis.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  }
}

function switchNet() {
  reset();
  error.value = "";
  void reload();
}

onMounted(async () => {
  try {
    nets.value = (await loadNets()) ?? [];
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  }
  await reload();
});

watch(netId, switchNet);
onBeforeUnmount(pause);
onDeactivated(pause);
</script>

<template>
  <section class="panel">
    <header class="panel-header">
      <h2>Работа сети Петри</h2>
      <p>
        {{ net?.note || "Каждый шаг запускает один случайный разрешённый переход." }}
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

    <div class="formula-strip">
      <code>{{ markingLabel }}</code>
      <span v-if="deadlock">тупик: переходов нет</span>
      <span v-else-if="enabled.length">разрешены: {{ enabled.join(", ") }}</span>
    </div>

    <div class="run-actions">
      <button class="btn" @click="reset">Сброс</button>
      <button class="btn" :disabled="!enabled.length || running" @click="step">
        Шаг
      </button>
      <button class="btn" :disabled="!enabled.length" @click="toggle">
        {{ running ? "Пауза" : "Пуск" }}
      </button>
    </div>

    <p v-if="error" class="error">{{ error }}</p>

    <PetriNetDiagram
      v-if="net"
      :net="net"
      :tokens="tokens"
      :enabled="enabled"
      :active="active"
      @fire="fire"
    />

    <article class="result-card">
      <h3>Срабатывания</h3>
      <div class="stats-grid">
        <div v-for="row in transitionRows" :key="row.id">
          <strong>переход {{ row.label }}</strong>
          <span>{{ formatCount(row.count) }}</span>
        </div>
      </div>
    </article>
  </section>
</template>

<style scoped>
.run-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.55rem;
  margin-top: var(--s-3);
}
</style>
