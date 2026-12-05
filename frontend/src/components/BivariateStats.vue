<script setup lang="ts">
import { computed } from "vue";
import type {
  Interval,
  Intervals,
  SampleStats,
  Test,
  TheoreticalStats,
} from "../../bindings/github.com/Dmitro44/IiSM/internal/bivariate/models";
import { formatNumber, formatPValue } from "../utils/format";

const props = defineProps<{
  sampleSize: number;
  stats: SampleStats;
  theoretical: TheoreticalStats;
  intervals: Intervals;
  tests: Test[];
}>();

interface EstimateRow {
  label: string;
  sample: number;
  theory: number;
}

const estimateRows = computed<EstimateRow[]>(() => [
  { label: "M(X)", sample: props.stats.meanX, theory: props.theoretical.meanX },
  { label: "M(Y)", sample: props.stats.meanY, theory: props.theoretical.meanY },
  {
    label: "D(X)",
    sample: props.stats.varianceX,
    theory: props.theoretical.varianceX,
  },
  {
    label: "D(Y)",
    sample: props.stats.varianceY,
    theory: props.theoretical.varianceY,
  },
  {
    label: "cov(X,Y)",
    sample: props.stats.covariance,
    theory: props.theoretical.covariance,
  },
  {
    label: "r(X,Y)",
    sample: props.stats.correlation,
    theory: props.theoretical.correlation,
  },
]);

interface IntervalRow {
  label: string;
  interval: Interval;
}

const intervalRows = computed<IntervalRow[]>(() => [
  { label: "M(X)", interval: props.intervals.meanX },
  { label: "M(Y)", interval: props.intervals.meanY },
  { label: "D(X)", interval: props.intervals.varianceX },
  { label: "D(Y)", interval: props.intervals.varianceY },
  { label: "r(X,Y)", interval: props.intervals.correlation },
]);

function hasInterval(interval: Interval): boolean {
  return !(interval.lower === 0 && interval.upper === 0);
}

interface TestHypotheses {
  h0: string;
  h1: string;
  accepted: string;
  rejected: string;
}

interface DisplayTest {
  test: Test;
  hypothesis: TestHypotheses;
  conclusion: string;
}

function testHypotheses(test: Test): TestHypotheses {
  const meanX = formatNumber(props.theoretical.meanX, 4);
  const meanY = formatNumber(props.theoretical.meanY, 4);
  const varianceX = formatNumber(props.theoretical.varianceX, 4);
  const varianceY = formatNumber(props.theoretical.varianceY, 4);
  const correlation = formatNumber(props.theoretical.correlation, 4);

  if (test.name === "Независимость X и Y") {
    return {
      h0: "X и Y независимы",
      h1: "X и Y зависимы",
      accepted: "нет оснований считать X и Y зависимыми",
      rejected: "X и Y зависимы",
    };
  }
  if (test.name.startsWith("Согласие X")) {
    return {
      h0: "X распределена по теоретическому закону",
      h1: "X распределена иначе",
      accepted: "нет оснований считать, что распределение X отличается от теоретического",
      rejected: "распределение X отличается от теоретического",
    };
  }
  if (test.name.startsWith("Согласие Y")) {
    return {
      h0: "Y распределена по теоретическому закону",
      h1: "Y распределена иначе",
      accepted: "нет оснований считать, что распределение Y отличается от теоретического",
      rejected: "распределение Y отличается от теоретического",
    };
  }
  if (test.name === "Математическое ожидание X") {
    return {
      h0: `M(X) = ${meanX}`,
      h1: `M(X) ≠ ${meanX}`,
      accepted: `нет оснований считать, что M(X) отличается от ${meanX}`,
      rejected: `M(X) отличается от ${meanX}`,
    };
  }
  if (test.name === "Математическое ожидание Y") {
    return {
      h0: `M(Y) = ${meanY}`,
      h1: `M(Y) ≠ ${meanY}`,
      accepted: `нет оснований считать, что M(Y) отличается от ${meanY}`,
      rejected: `M(Y) отличается от ${meanY}`,
    };
  }
  if (test.name === "Дисперсия X") {
    return {
      h0: `D(X) = ${varianceX}`,
      h1: `D(X) ≠ ${varianceX}`,
      accepted: `нет оснований считать, что D(X) отличается от ${varianceX}`,
      rejected: `D(X) отличается от ${varianceX}`,
    };
  }
  if (test.name === "Дисперсия Y") {
    return {
      h0: `D(Y) = ${varianceY}`,
      h1: `D(Y) ≠ ${varianceY}`,
      accepted: `нет оснований считать, что D(Y) отличается от ${varianceY}`,
      rejected: `D(Y) отличается от ${varianceY}`,
    };
  }
  if (test.name === "Корреляция") {
    return {
      h0: `ρ(X,Y) = ${correlation}`,
      h1: `ρ(X,Y) ≠ ${correlation}`,
      accepted: `нет оснований считать, что ρ(X,Y) отличается от ${correlation}`,
      rejected: `ρ(X,Y) отличается от ${correlation}`,
    };
  }
  return {
    h0: "утверждение, указанное в названии критерия",
    h1: "отрицание H₀",
    accepted: "нет оснований отвергать H₀",
    rejected: "H₀ отвергается",
  };
}

function testConclusion(test: Test, hypothesis: TestHypotheses): string {
  if (!test.valid) {
    return test.note ? `Критерий неприменим: ${test.note}` : "Критерий неприменим.";
  }
  const comparison = test.pValue < test.alpha ? "p < α" : "p ≥ α";
  return test.accepted
    ? `${comparison}, значит H₀ не отвергается: ${hypothesis.accepted}.`
    : `${comparison}, значит H₀ отвергается: ${hypothesis.rejected}.`;
}

const displayTests = computed<DisplayTest[]>(() =>
  (props.tests ?? []).map((test) => {
    const hypothesis = testHypotheses(test);
    return { test, hypothesis, conclusion: testConclusion(test, hypothesis) };
  }),
);
</script>

<template>
  <div class="bivariate-stats">
    <article class="result-card">
      <h3>Точечные оценки</h3>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Параметр</th>
              <th>Выборка</th>
              <th>Теория</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in estimateRows" :key="row.label">
              <td><var>{{ row.label }}</var></td>
              <td>{{ formatNumber(row.sample, 4) }}</td>
              <td>{{ formatNumber(row.theory, 4) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </article>

    <article class="result-card">
      <h3>Интервальные оценки</h3>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Параметр</th>
              <th>Нижняя граница</th>
              <th>Верхняя граница</th>
              <th>Доверительная вероятность</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in intervalRows" :key="row.label">
              <td><var>{{ row.label }}</var></td>
              <template v-if="hasInterval(row.interval)">
                <td>{{ formatNumber(row.interval.lower, 4) }}</td>
                <td>{{ formatNumber(row.interval.upper, 4) }}</td>
                <td>{{ formatNumber(row.interval.confidence, 3) }}</td>
              </template>
              <template v-else>
                <td title="интервал не построен">—</td>
                <td title="интервал не построен">—</td>
                <td>—</td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
    </article>

    <article class="result-card">
      <h3>Проверка гипотез</h3>

      <div v-for="item in displayTests" :key="item.test.name" class="test-card">
        <div class="test-head">
          <strong>{{ item.test.name }}</strong>
          <span
            :class="[
              'test-verdict',
              item.test.valid
                ? item.test.accepted
                  ? 'accepted'
                  : 'rejected'
                : 'rejected',
            ]"
          >
            {{
              item.test.valid
                ? item.test.accepted
                  ? "H₀ не отвергается"
                  : "H₀ отвергается"
                : "Критерий неприменим"
            }}
          </span>
        </div>
        <div class="test-hypotheses">
          <p class="test-hypothesis">
            <span class="test-hypothesis-label">H₀:</span> {{ item.hypothesis.h0 }}
          </p>
          <p class="test-hypothesis">
            <span class="test-hypothesis-label">H₁:</span> {{ item.hypothesis.h1 }}
          </p>
        </div>
        <div class="stats-grid test-stats">
          <div>
            <strong>Статистика</strong>
            <span>{{ formatNumber(item.test.statistic) }}</span>
          </div>
          <div>
            <strong>Степени свободы</strong>
            <span
              v-if="item.test.degreesOfFreedom === 0"
              title="для z-критерия число степеней свободы не используется"
            >
              —
            </span>
            <span v-else>{{ item.test.degreesOfFreedom }}</span>
          </div>
          <div>
            <strong><var>p</var>-значение</strong>
            <span>{{ formatPValue(item.test.pValue) }}</span>
          </div>
          <div>
            <strong>Уровень <var>α</var></strong>
            <span>{{ formatNumber(item.test.alpha, 3) }}</span>
          </div>
        </div>
        <p class="test-conclusion">{{ item.conclusion }}</p>
        <p v-if="item.test.note" class="result-note">{{ item.test.note }}</p>
      </div>

      <p class="result-note">
        Среднее проверяется t-критерием Стьюдента, дисперсия — критерием
        <var>χ²</var>, корреляция — преобразованием Фишера. Критерий согласия —
        <var>χ²</var> Пирсона; для независимости строится таблица сопряжённости.
      </p>
    </article>
  </div>
</template>
