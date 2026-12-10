import { Spinner } from "@/components/ui/spinner";

// Shown only when this kiosk has never received a catalog and cannot reach
// the dashboard yet. Once a catalog arrives the checkout opens by itself.
export function CatalogWaiting({ dashboardUrl }: { dashboardUrl: string }) {
  return (
    <main className="grid h-dvh place-items-center bg-background p-8">
      <div className="flex max-w-md flex-col items-center gap-5 text-center motion-safe:animate-in motion-safe:fade-in motion-safe:duration-500">
        <Spinner className="size-8 text-primary" />
        <div className="flex flex-col gap-2">
          <h1 className="text-3xl font-semibold tracking-tight text-balance">
            Getting the catalog ready
          </h1>
          <p className="text-lg text-muted-foreground text-pretty">
            This checkout opens by itself as soon as the product list arrives.
          </p>
        </div>
        <p className="mt-6 font-mono text-xs text-muted-foreground/80">
          Connecting to {dashboardUrl}
        </p>
      </div>
    </main>
  );
}
