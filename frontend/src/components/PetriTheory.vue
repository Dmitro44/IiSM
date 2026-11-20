<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { analyze, loadNets, netId, rates, simulate } from "../services/petri";
import type { Analysis, Net, SimulationResult } from "../services/petri";
import { formatCount, formatNumber, formatPercent } from "../utils/format";

const nets = ref<Net[]>([]);
const analysis = ref<Analysis | null>(null);
const simulation = ref<SimulationResult | null>(null);
const firings = ref(100000);
const loadingSimulation = ref(false);
const error = ref("");

const MAX_FIRINGS = 2000000;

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

const theory = computed(() => analysis.value?.theory ?? null);
const classRows = computed(() => analysis.value?.class ?? []);
const properties = computed(() => analysis.value?.properties ?? []);
const invariants = computed(() => analysis.value?.invariants ?? []);

const conflictLines = computed(() =>
  (analysis.value?.conflicts ?? []).map(
    (pair) =>
      `${pair.transitions?.join(" и ")} конфликтуют за позицию ${pair.place} ` +
      `в маркировке (${(pair.marking ?? []).join(", ")})`,
  ),
);

const parallelLines = computed(() =>
  (analysis.value?.parallel ?? []).map(
    (pair) =>
      `${pair.transitions?.join(" и ")} могут сработать параллельно ` +
      `в маркировке (${(pair.marking ?? []).join(", ")})`,
  ),
);

function labelOf(id: string): string {
  const transition = (net.value?.transitions ?? []).find(
    (item) => item.id === id,
  );
  return transition?.label || id;
}

const firingRows = computed(() =>
  (theory.value?.transitions ?? []).map((id, index) => ({
    id,
    label: labelOf(id),
    expected: formatNumber(theory.value?.expectedFirings?.[index] ?? 0, 3),
    actual: formatCount(simulation.value?.firings?.[index] ?? 0),
  })),
);

const markingRows = computed(() => {
  const probabilities = theory.value?.markingProb ?? [];
  const times = simulation.value?.markingTime ?? [];
  const total = simulation.value?.modelTime ?? 0;
  return (analysis.value?.markings ?? []).map((marking, index) => ({
    index,
    text: (marking.tokens ?? []).join(" "),
    probability: formatNumber(probabilities[index] ?? 0, 4),
    share: formatNumber(total > 0 ? (times[index] ?? 0) / total : 0, 4),
  }));
});

const throughputRows = computed(() => {
  const time = simulation.value?.modelTime ?? 0;
  const ids = theory.value?.transitions ?? [];
  const throughput = theory.value?.throughput ?? [];
  const firingsDone = simulation.value?.firings ?? [];
  return ids.map((id, index) => ({
    id,
    label: labelOf(id),
    theory: formatNumber(throughput[index] ?? 0, 4),
    simulated: formatNumber(
      time > 0 ? (firingsDone[index] ?? 0) / time : 0,
      4,
    ),
  }));
});

const placeRows = computed(() => {
  const means = theory.value?.placeMeans ?? [];
  const simulated = simulation.value?.placeMeans ?? [];
  return (net.value?.places ?? []).map((place, index) => ({
    id: place.id,
    label: place.label || place.id,
    theory: formatNumber(means[index] ?? 0, 3),
    simulated: formatNumber(simulated[index] ?? 0, 3),
  }));
});

function setRate(index: number, event: Event) {
  const value = Number((event.target as HTMLInputElement).value);
  if (!(value > 0)) {
    return;
  }
  const next = [...rates.value];
  next[index] = value;
  rates.value = next;
}

async function reload() {
  error.value = "";
  try {
    analysis.value = await analyze();
    simulation.value = null;
  } catch (err) {
    analysis.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  }
}

// Поглощающая цепь обрывается на первых шагах, поэтому один прогон ничего не
// показывает: повторяем имитацию и усредняем результат.
const ABSORBING_RUNS = 2000;

async function runSimulation() {
  error.value = "";
  if (!(firings.value >= 1) || firings.value > MAX_FIRINGS) {
    error.value = `Число срабатываний должно быть от 1 до ${formatCount(MAX_FIRINGS)}.`;
    return;
  }

  loadingSimulation.value = true;
  try {
    const steps = Math.round(firings.value);
    const runs = theory.value?.absorbing ? ABSORBING_RUNS : 1;
    const seed = Math.floor(Math.random() * 1000000) + 1;
    simulation.value = await simulate(steps, runs, seed);
  } catch (err) {
    simulation.value = null;
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loadingSimulation.value = false;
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

watch([netId, rates], reload);
</script>

<template>
  <section class="panel">
    <header class="panel-header">
      <h2>Свойства и теория</h2>
      <p>
        Класс сети, её свойства и инварианты, а также сравнение стационарной
        теории с имитацией.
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
      <label
        v-for="(transition, index) in net?.transitions ?? []"
        :key="transition.id"
        class="field"
      >
        <span>интенсивность {{ transition.label || transition.id }}</span>
        <input
          type="number"
          min="0.0001"
          step="0.1"
          :value="rates[index]"
          @input="setRate(index, $event)"
        />
      </label>
    </div>

    <p v-if="error" class="error">{{ error }}</p>

    <template v-if="analysis">
      <article class="result-card">
        <h3>Класс сети</h3>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Признак</th>
                <th>Значение</th>
                <th>Выполняется</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in classRows" :key="row.name">
                <td>{{ row.name }}</td>
                <td>{{ row.value }}</td>
                <td>
                  <span class="verdict" :class="row.holds ? 'ok' : 'bad'">
                    {{ row.holds ? "✓" : "✗" }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </article>

      <article class="result-card">
        <h3>Свойства</h3>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Свойство</th>
                <th>Значение</th>
                <th>Выполняется</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in properties" :key="row.name">
                <td>{{ row.name }}</td>
                <td>{{ row.value }}</td>
                <td>
                  <span class="verdict" :class="row.holds ? 'ok' : 'bad'">
                    {{ row.holds ? "✓" : "✗" }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </article>

      <article class="result-card">
        <h3>Инварианты</h3>
        <ul v-if="invariants.length" class="plain-list">
          <li v-for="(invariant, index) in invariants" :key="index">
            {{ invariant.text }}
          </li>
        </ul>
        <p v-else class="result-note">инвариантов нет</p>
      </article>

      <article class="result-card">
        <h3>Параллельность и конфликты</h3>
        <div class="block">
          <h4>Конфликты</h4>
          <ul v-if="conflictLines.length" class="plain-list">
            <li v-for="line in conflictLines" :key="line">{{ line }}</li>
          </ul>
          <p v-else class="result-note">конфликтов нет</p>
        </div>
        <div class="block">
          <h4>Параллельные переходы</h4>
          <ul v-if="parallelLines.length" class="plain-list">
            <li v-for="line in parallelLines" :key="line">{{ line }}</li>
          </ul>
          <p v-else class="result-note">
            переходы не могут срабатывать параллельно
          </p>
        </div>
      </article>

      <article class="result-card">
        <h3>Теория и имитация</h3>
        <div class="controls-grid">
          <label class="field">
            <span>число срабатываний</span>
            <input
              v-model.number="firings"
              type="number"
              min="1"
              :max="MAX_FIRINGS"
              step="10000"
            />
          </label>
          <div class="field">
            <button
              class="btn"
              :disabled="loadingSimulation"
              @click="runSimulation"
            >
              {{ loadingSimulation ? "Имитация..." : "Запустить имитацию" }}
            </button>
          </div>
        </div>

        <template v-if="simulation && theory">
          <p class="result-note">
            {{ theory.absorbing ? `Среднее по ${simulation.runs} прогонам:` : "В последнем прогоне:" }}
            {{ formatNumber(simulation.steps, 2) }} шагов, модельное время
            {{ formatNumber(simulation.modelTime, 3) }}.
          </p>

          <template v-if="theory.absorbing">
            <p class="result-note">
              Сеть не является живой: рано или поздно она наверняка попадает в
              тупик, вероятность поглощения —
              {{ formatPercent(theory.absorptionProb) }}.
            </p>

            <div class="stats-grid">
              <div>
                <strong>шагов по теории</strong>
                <span>{{ formatNumber(theory.expectedSteps, 3) }}</span>
              </div>
              <div>
                <strong>шагов в имитации</strong>
                <span>{{ formatNumber(simulation.steps, 2) }}</span>
              </div>
            </div>

            <div class="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Переход</th>
                    <th>Теория: среднее число срабатываний</th>
                    <th>Имитация: среднее за прогон</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in firingRows" :key="row.id">
                    <td>{{ row.label }}</td>
                    <td>{{ row.expected }}</td>
                    <td>{{ row.actual }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>

          <template v-else>
            <h4>Маркировки</h4>
            <div class="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Маркировка</th>
                    <th>Теория</th>
                    <th>Имитация</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in markingRows" :key="row.index">
                    <td>{{ row.text }}</td>
                    <td>{{ row.probability }}</td>
                    <td>{{ row.share }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <h4>Переходы</h4>
            <div class="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Переход</th>
                    <th>Теория: интенсивность срабатываний</th>
                    <th>Имитация: срабатываний за единицу времени</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in throughputRows" :key="row.id">
                    <td>{{ row.label }}</td>
                    <td>{{ row.theory }}</td>
                    <td>{{ row.simulated }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <h4>Позиции</h4>
            <div class="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Позиция</th>
                    <th>Теория: среднее число фишек</th>
                    <th>Имитация: среднее число фишек</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="row in placeRows" :key="row.id">
                    <td>{{ row.label }}</td>
                    <td>{{ row.theory }}</td>
                    <td>{{ row.simulated }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </template>
        </template>
      </article>

      <article v-if="analysis.summary" class="result-card">
        <h3>Итог</h3>
        <p class="result-note">{{ analysis.summary }}</p>
      </article>
    </template>
  </section>
</template>

<style scoped>
.verdict {
  font-weight: 700;
}

.controls-grid .btn {
  align-self: flex-start;
}

.verdict.ok {
  color: #b5bd68;
}

.verdict.bad {
  color: #ff8d9d;
}

.plain-list {
  margin: 0;
  padding-left: 1.1rem;
  line-height: 1.6;
}

.block + .block {
  margin-top: 1.1rem;
}

.block h4 {
  margin-bottom: 0.45rem;
}

.table-wrap + h4,
.result-note + h4 {
  margin-top: 1.1rem;
}
</style>
