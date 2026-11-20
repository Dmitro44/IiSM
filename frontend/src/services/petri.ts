import { ref } from "vue";
import {
  Analyze,
  Nets,
  Reachability,
  Simulate,
} from "../../bindings/github.com/Dmitro44/IiSM/internal/petri/petriservice";
import type {
  Analysis,
  Net,
  ReachabilityResult,
  SimulationResult,
} from "../../bindings/github.com/Dmitro44/IiSM/internal/petri/models";

export type {
  Analysis,
  Arc,
  Invariant,
  Marking,
  MarkingEdge,
  Net,
  Pair,
  PathStep,
  Place,
  Property,
  ReachabilityResult,
  SimulationResult,
  Theory,
  Transition,
} from "../../bindings/github.com/Dmitro44/IiSM/internal/petri/models";

// Все три вкладки работают с одной сетью и одним набором интенсивностей,
// поэтому выбор сети и ставки живут здесь, а не в компонентах.
export const netId = ref("fig1a");
export const rates = ref<number[]>([1, 1, 1, 1]);

export function loadNets(): Promise<Net[] | null> {
  return Nets();
}

export function analyze(): Promise<Analysis> {
  return Analyze({ netId: netId.value, rates: [...rates.value] });
}

export function checkReachability(
  target: number[],
): Promise<ReachabilityResult> {
  return Reachability({ netId: netId.value, target: [...target] });
}

export function simulate(
  firings: number,
  runs: number,
  seed: number,
): Promise<SimulationResult> {
  return Simulate({
    netId: netId.value,
    rates: [...rates.value],
    firings,
    runs,
    seed,
  });
}
