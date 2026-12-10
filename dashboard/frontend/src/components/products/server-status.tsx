import { useState } from "react";
import { CheckIcon, CopyIcon, TriangleAlertIcon } from "lucide-react";

import type { ServerInfo } from "@bindings/openssc/dashboard/products";

import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

// Tells the owner the address to give each kiosk, or why kiosks can't
// connect.
export function ServerStatus({ info }: { info: ServerInfo | null }) {
  const [copied, setCopied] = useState(false);
  if (!info) return null;

  if (info.error) {
    return (
      <p
        role="alert"
        className="flex max-w-xl items-start gap-2 text-sm text-destructive"
      >
        <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" />
        {info.error}
      </p>
    );
  }

  const [primary, ...others] = info.addresses ?? [];
  if (!primary) return null;

  async function copy() {
    await navigator.clipboard.writeText(primary);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <div className="flex items-center gap-2 text-sm text-muted-foreground">
      <span className="relative flex size-2" aria-hidden>
        <span className="absolute inline-flex size-full rounded-full bg-success opacity-60 motion-safe:animate-ping motion-safe:[animation-duration:2.5s]" />
        <span className="relative inline-flex size-2 rounded-full bg-success" />
      </span>
      <span>Kiosks connect at</span>
      <code className="rounded-md bg-muted px-1.5 py-0.5 font-mono text-[0.8rem] text-foreground select-text">
        {primary}
      </code>
      <Button
        variant="ghost"
        size="icon-sm"
        onClick={copy}
        aria-label={copied ? "Address copied" : "Copy address"}
      >
        {copied ? <CheckIcon className="text-success" /> : <CopyIcon />}
      </Button>
      {others.length > 0 && (
        <Tooltip>
          <TooltipTrigger
            render={
              <button
                type="button"
                className="rounded-sm text-xs underline decoration-dotted underline-offset-4 outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
              />
            }
          >
            {others.length} more
          </TooltipTrigger>
          <TooltipContent>
            <ul className="font-mono text-xs">
              {others.map((a) => (
                <li key={a}>{a}</li>
              ))}
            </ul>
          </TooltipContent>
        </Tooltip>
      )}
    </div>
  );
}
