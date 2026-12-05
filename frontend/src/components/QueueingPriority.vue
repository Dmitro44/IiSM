<script setup lang="ts">
import { computed, ref } from "vue";
import QueueingStateGraph from "./QueueingStateGraph.vue";
import QueueingTraceChart from "./QueueingTraceChart.vue";
import type {
  QueueingRequest,
  QueueingResult,
} from "../services/queueingService";
import { simulateQueueing } from "../services/queueingService";
import { formatCount, formatNumber } from "../utils/format";

const lambda1 = ref(1);
const lambda2 = ref(2);
const mu = ref(1);
const duration = ref(10000);
const seed = ref(0);

const result = ref<QueueingResult | null>(null);
const loading = ref(false);
const error = ref("");

const stateRows = computed(() =>
  (result.value?.states ?? []).map((state) => ({
    key: `${state.first},${state.second}`,
    label: `(${state.first}, ${state.second})`,
    theoretical: formatNumber(state.theoretical, 4),
    simulated: formatNumber(state.simulated, 4),
    deviation: formatNumber(state.simulated - state.theoretical, 4),
  })),
);

type MetricRow = {
  key: string;
  label: string;
  sub?: string;
  tail?: string;
  theoretical: string;
  simulated: string;
};

const metricRows = computed<MetricRow[]>(() => {
  const value = result.value;
  if (!value) {
    return [];
  }
  const { theoretical, simulated } = value;

  return [
    {
      key: "rejectFirst",
      label: "P",
      sub: "отк",
      tail: "(I)",
      theoretical: formatNumber(theoretical.rejectFirst, 4),
      simulated: formatNumber(simulated.rejectFirst, 4),
    },
    {
      key: "rejectSecond",
      label: "P",
      sub: "отк",
      tail: "(II)",
      theoretical: formatNumber(theoretical.rejectSecond, 4),
      simulated: formatNumber(simulated.rejectSecond, 4),
    },
    {
      key: "servedFirst",
      label: "A₁, заявок/мин",
      theoretical: formatNumber(theoretical.servedFirst, 3),
      simulated: formatNumber(simulated.servedFirst, 3),
    },
    {
      key: "servedSecond",
      label: "A₂, заявок/мин",
      theoretical: formatNumber(theoretical.servedSecond, 3),
      simulated: formatNumber(simulated.servedSecond, 3),
    },
    {
      key: "busyChannels",
      label: "K — среднее число занятых каналов",
      theoretical: formatNumber(theoretical.busyChannels, 3),
      simulated: formatNumber(simulated.busyChannels, 3),
    },
  ];
});

function validate(): string {
  if (!(lambda1.value > 0) || !(lambda2.value > 0) || !(mu.value > 0)) {
    return "Интенсивности λ₁, λ₂ и μ должны быть положительными.";
  }
  if (!(duration.value > 0) || duration.value > 1000000) {
    return "Модельное время T должно быть положительным и не больше 1 000 000.";
  }
  return "";
}

async function run() {
  error.value = "";
  const validation = validate();
  if (validation) {
    error.value = validation;
    return;
  }

  const request: QueueingRequest = {
    lambda1: lambda1.value,
    lambda2: lambda2.value,
    mu: mu.value,
    duration: duration.value,
    seed: seed.value,
  };

  loading.value = true;
  try {
    result.value = await simulateQueueing(request);
  } catch (err) {
    result.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <section class="panel">
    <header class="panel-header">
      <h2>Система с отказами и приоритетом</h2>
      <p>
        Два канала без очереди и два пуассоновских потока заявок: если оба
        канала заняты, заявка I типа вытесняет из системы заявку II типа.
      </p>
    </header>

    <div class="formula-strip">
      <code>r + j ≤ 2</code>
      <span><var>r</var> — заявки I, <var>j</var> — заявки II в системе</span>
    </div>

    <div class="controls-grid">
      <label class="field">
        <span><var>λ</var>₁, 1/мин</span>
        <input v-model.number="lambda1" type="number" min="0.0001" step="0.1" />
      </label>
      <label class="field">
        <span><var>λ</var>₂, 1/мин</span>
        <input v-model.number="lambda2" type="number" min="0.0001" step="0.1" />
      </label>
      <label class="field">
        <span><var>μ</var>, 1/мин</span>
        <input v-model.number="mu" type="number" min="0.0001" step="0.1" />
      </label>
      <label class="field">
        <span><var>T</var>, мин</span>
        <input
          v-model.number="duration"
          type="number"
          min="1"
          max="1000000"
          step="1000"
        />
      </label>
      <label class="field">
        <span>Сид (0 — случайно)</span>
        <input v-model.number="seed" type="number" step="1" />
      </label>
    </div>

    <div class="actions">
      <button class="btn" :disabled="loading" @click="run">
        {{ loading ? "Расчёт..." : "Смоделировать" }}
      </button>
    </div>

    <p v-if="error" class="error">{{ error }}</p>

    <template v-if="result">
      <article class="result-card">
        <h3>Размеченный граф состояний</h3>
        <p class="result-note">
          Вероятности состояний — стационарные, из решения уравнений баланса.
        </p>
        <QueueingStateGraph
          :states="result.states ?? []"
          :transitions="result.transitions ?? []"
        />
      </article>

      <article class="result-card">
        <h3>Ход моделирования</h3>
        <p class="result-note">
          Первые {{ result.trace?.length ?? 0 }} изменений состояния: две дорожки —
          каналы; зелёный блок — заявка I, синий — заявка II, тёмный — свободен;
          короткое состояние выглядит тонкой линией.
        </p>
        <QueueingTraceChart :trace="result.trace ?? []" />
      </article>

      <article class="result-card">
        <h3>Вероятности состояний</h3>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Состояние (<var>r</var>, <var>j</var>)</th>
                <th>Теория</th>
                <th>Имитация</th>
                <th>Отклонение</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in stateRows" :key="row.key">
                <td>{{ row.label }}</td>
                <td>{{ row.theoretical }}</td>
                <td>{{ row.simulated }}</td>
                <td>{{ row.deviation }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </article>

      <article class="result-card">
        <h3>Характеристики эффективности</h3>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Показатель</th>
                <th>Теория</th>
                <th>Имитация</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in metricRows" :key="row.key">
                <td>{{ row.label }}<sub v-if="row.sub">{{ row.sub }}</sub>{{ row.tail }}</td>
                <td>{{ row.theoretical }}</td>
                <td>{{ row.simulated }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </article>

      <p class="result-note">
        Смоделировано {{ formatCount(result.duration) }} мин: пришло
        {{ formatCount(result.arrivalsFirst) }} заявок I типа и
        {{ formatCount(result.arrivalsSecond) }} заявок II типа, вытеснений —
        {{ formatCount(result.preempted) }}.
      </p>
    </template>
  </section>
</template>
