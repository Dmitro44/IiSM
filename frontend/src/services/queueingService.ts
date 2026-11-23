import { SimulateQueueing } from "../../bindings/github.com/Dmitro44/IiSM/internal/queueing/queueingservice";
import type {
  Metrics,
  QueueingRequest,
  QueueingResult,
  StateProbability,
  TracePoint,
  Transition,
} from "../../bindings/github.com/Dmitro44/IiSM/internal/queueing/models";

export type {
  Metrics,
  QueueingRequest,
  QueueingResult,
  StateProbability,
  TracePoint,
  Transition,
};

export function simulateQueueing(
  request: QueueingRequest,
): Promise<QueueingResult> {
  return SimulateQueueing(request);
}
