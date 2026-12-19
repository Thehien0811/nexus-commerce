import { Check, Circle } from "lucide-react";
import type { OrderStatus } from "@nexus/api-client";
import { ORDER_STATUS_LABELS, ORDER_STATUS_STEPS } from "@/lib/format";

export function OrderTimeline({ status }: { status: OrderStatus }) {
  if (status === "cancelled") {
    return <p className="text-sm text-red-600">This order was cancelled.</p>;
  }

  const currentIndex = status === "pending" ? -1 : ORDER_STATUS_STEPS.indexOf(status);
  const steps = status === "pending" ? ["pending" as OrderStatus, ...ORDER_STATUS_STEPS] : ORDER_STATUS_STEPS;
  const activeIndex = status === "pending" ? 0 : currentIndex;

  return (
    <ol className="flex flex-col gap-4 sm:flex-row sm:items-start sm:gap-0">
      {steps.map((step, index) => {
        const complete = index < activeIndex || (index === activeIndex && status !== "pending");
        const active = index === activeIndex;
        return (
          <li key={step} className="flex flex-1 items-start gap-3 sm:flex-col sm:items-center sm:text-center">
            <div className="flex items-center sm:w-full">
              <div
                className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-full border-2 ${
                  complete
                    ? "border-zinc-900 bg-zinc-900 text-white"
                    : active
                      ? "border-zinc-900 bg-white text-zinc-900"
                      : "border-zinc-200 bg-white text-zinc-400"
                }`}
              >
                {complete ? <Check className="h-4 w-4" /> : <Circle className="h-3 w-3 fill-current" />}
              </div>
              {index < steps.length - 1 ? (
                <div className={`hidden h-0.5 flex-1 sm:block ${complete ? "bg-zinc-900" : "bg-zinc-200"}`} />
              ) : null}
            </div>
            <div className="sm:mt-2">
              <p className={`text-sm font-medium ${complete || active ? "text-zinc-900" : "text-zinc-400"}`}>
                {step === "pending" ? "Awaiting payment" : ORDER_STATUS_LABELS[step]}
              </p>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
