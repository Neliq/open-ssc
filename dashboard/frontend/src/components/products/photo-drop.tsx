import { useRef, useState } from "react";
import { ImageUpIcon } from "lucide-react";

import { Service as Products } from "@bindings/openssc/dashboard/products";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "@/lib/utils";

import { errorText, fieldError, fileToBase64, tintFor } from "./format";

const MAX_BYTES = 5 * 1024 * 1024;

// Pick or drop a cut-out photo. It is uploaded straight away (the store
// checks the format and transparency) and previewed on the same tint the
// kiosk uses.
export function PhotoDrop({
  image,
  categoryId,
  error,
  onChange,
}: {
  image: string;
  categoryId: string;
  error?: string;
  onChange: (image: string, error?: string) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [dragging, setDragging] = useState(false);

  async function take(file: File | undefined) {
    if (!file) return;
    if (file.size > MAX_BYTES) {
      onChange(image, "Use a photo under 5 MB");
      return;
    }
    setBusy(true);
    try {
      onChange(await Products.UploadPhoto(await fileToBase64(file)));
    } catch (err) {
      onChange(image, fieldError(err)?.message ?? errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div
        onDragOver={(e) => {
          e.preventDefault();
          setDragging(true);
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          e.preventDefault();
          setDragging(false);
          take(e.dataTransfer.files[0]);
        }}
        className={cn(
          "relative grid h-48 place-items-center overflow-hidden rounded-xl border transition-colors",
          tintFor(categoryId),
          dragging ? "border-primary ring-3 ring-ring/40" : "border-border",
          error && "border-destructive",
        )}
      >
        {image ? (
          // eslint-disable-next-line @next/next/no-img-element -- local file served by the Go side
          <img
            src={image}
            alt="Product photo"
            draggable={false}
            className="size-full object-contain p-5 drop-shadow-[0_6px_8px_rgb(0_0_0/0.22)]"
          />
        ) : (
          <div className="flex flex-col items-center gap-2 px-6 text-center text-sm text-muted-foreground">
            <ImageUpIcon className="size-8" strokeWidth={1.5} />
            <span>Drop a cut-out photo here</span>
            <span className="text-xs">PNG or WebP with a transparent background</span>
          </div>
        )}
        {busy && (
          <div className="absolute inset-0 grid place-items-center bg-background/60">
            <Spinner className="size-6 text-primary" />
          </div>
        )}
      </div>
      <div className="flex items-center gap-3">
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={busy}
          onClick={() => input.current?.click()}
        >
          {image ? "Replace photo" : "Choose photo"}
        </Button>
        {error && (
          <p className="text-sm text-destructive" role="alert">
            {error}
          </p>
        )}
      </div>
      <input
        ref={input}
        type="file"
        accept="image/png,image/webp"
        className="sr-only"
        tabIndex={-1}
        aria-hidden
        onChange={(e) => {
          take(e.target.files?.[0]);
          e.target.value = "";
        }}
      />
    </div>
  );
}
