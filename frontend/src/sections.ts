import SimpleEvent from "./components/SimpleEvent.vue";
import ComplexEvents from "./components/ComplexEvents.vue";
import DependentEvents from "./components/DependentEvents.vue";
import FullGroupEvents from "./components/FullGroupEvents.vue";
import WheelOfFortune from "./components/WheelOfFortune.vue";
import ContinuousVariable from "./components/ContinuousVariable.vue";
import DiscreteVariable from "./components/DiscreteVariable.vue";
import BivariateContinuous from "./components/BivariateContinuous.vue";
import BivariateDiscrete from "./components/BivariateDiscrete.vue";
import QueueingPriority from "./components/QueueingPriority.vue";
import PetriModel from "./components/PetriModel.vue";
import PetriMarkings from "./components/PetriMarkings.vue";
import PetriTheory from "./components/PetriTheory.vue";
import type { LabSection } from "./types/navigation";

export const sections: LabSection[] = [
  {
    id: "events",
    label: "События",
    description:
      "Простые, независимые и зависимые события, полная группа и колесо фортуны.",
    icon: "events",
    tasks: [
      { id: "simple", label: "Простое событие", component: SimpleEvent },
      { id: "complex", label: "Независимые события", component: ComplexEvents },
      {
        id: "dependent",
        label: "Зависимые события",
        component: DependentEvents,
      },
      { id: "fullGroup", label: "Полная группа", component: FullGroupEvents },
      { id: "wheel", label: "Колесо фортуны", component: WheelOfFortune },
    ],
  },
  {
    id: "variables",
    label: "Величины",
    description:
      "Непрерывные и дискретные величины, статистические оценки и критерии согласия.",
    icon: "variables",
    tasks: [
      { id: "continuous", label: "Непрерывная СВ", component: ContinuousVariable },
      { id: "discrete", label: "Дискретная СВ", component: DiscreteVariable },
    ],
  },
  {
    id: "bivariate",
    label: "Двумерные величины",
    description:
      "Двумерная НСВ варианта 3 и двумерная ДСВ: независимость, условные распределения, оценки и критерии.",
    icon: "bivariate",
    tasks: [
      {
        id: "continuous",
        label: "Непрерывная 2D",
        component: BivariateContinuous,
      },
      { id: "discrete", label: "Дискретная 2D", component: BivariateDiscrete },
    ],
  },
  {
    id: "queueing",
    label: "СМО",
    description:
      "Двухканальная система с отказами и приоритетом заявок I типа (вариант 21).",
    icon: "queueing",
    tasks: [
      {
        id: "priority",
        label: "Приоритетные заявки",
        component: QueueingPriority,
      },
    ],
  },
  {
    id: "petri",
    label: "Сети Петри",
    description:
      "Сети Петри из задания: работа сети, граф маркировок, класс и свойства, сравнение теории с имитацией.",
    icon: "petri",
    tasks: [
      { id: "model", label: "Модель", component: PetriModel },
      {
        id: "markings",
        label: "Граф маркировок",
        component: PetriMarkings,
      },
      {
        id: "theory",
        label: "Свойства и теория",
        component: PetriTheory,
      },
    ],
  },
];
