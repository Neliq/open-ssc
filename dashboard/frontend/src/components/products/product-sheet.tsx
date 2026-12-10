import { useState } from "react";

import type { Category, Product } from "@bindings/openssc/catalog";
import { Service as Products } from "@bindings/openssc/dashboard/products";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";

import { errorText, fieldError, parsePrice, priceText } from "./format";
import { PhotoDrop } from "./photo-drop";

type Errors = Partial<Record<"name" | "detail" | "categoryId" | "priceCents" | "barcode" | "image" | "form", string>>;

/** The product being edited, or "new" for an empty form. */
export type Editing = Product | "new";

export function ProductSheet({
  editing,
  categories,
  onClose,
  onSaved,
  onDeleted,
}: {
  editing: Editing | null;
  categories: Category[];
  onClose: () => void;
  onSaved: (p: Product, isNew: boolean) => void;
  onDeleted: (p: Product) => void;
}) {
  return (
    <Sheet open={editing !== null} onOpenChange={(open) => !open && onClose()}>
      <SheetContent className="w-full gap-0 sm:max-w-md">
        {editing !== null && (
          // Keyed so each opening starts from that product's values.
          <ProductForm
            key={editing === "new" ? "new" : editing.id}
            editing={editing}
            categories={categories}
            onClose={onClose}
            onSaved={onSaved}
            onDeleted={onDeleted}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}

function ProductForm({
  editing,
  categories,
  onClose,
  onSaved,
  onDeleted,
}: {
  editing: Editing;
  categories: Category[];
  onClose: () => void;
  onSaved: (p: Product, isNew: boolean) => void;
  onDeleted: (p: Product) => void;
}) {
  const isNew = editing === "new";
  const start: Product = isNew
    ? {
        id: "",
        name: "",
        detail: "",
        categoryId: categories[0]?.id ?? "",
        priceCents: 0,
        barcode: "",
        image: "",
        onSale: true,
        position: 0,
      }
    : editing;

  const [draft, setDraft] = useState<Product>(start);
  const [price, setPrice] = useState(isNew ? "" : priceText(start.priceCents));
  const [errors, setErrors] = useState<Errors>({});
  const [saving, setSaving] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  function set<K extends keyof Product>(key: K, value: Product[K]) {
    setDraft((d) => ({ ...d, [key]: value }));
    setErrors((e) => ({ ...e, [key]: undefined, form: undefined }));
  }

  async function save(e: React.FormEvent) {
    e.preventDefault();
    const cents = parsePrice(price);
    if (cents === null) {
      setErrors({ priceCents: "Enter a price like 3.25" });
      return;
    }
    if (!draft.image) {
      setErrors({ image: "Add a photo so customers can recognise it" });
      return;
    }
    setSaving(true);
    try {
      const saved = await Products.SaveProduct({ ...draft, priceCents: cents });
      onSaved(saved, isNew);
    } catch (err) {
      const fe = fieldError(err);
      setErrors(fe ? { [fe.field]: fe.message } : { form: errorText(err) });
    } finally {
      setSaving(false);
    }
  }

  async function remove() {
    if (isNew) return;
    try {
      await Products.DeleteProduct(editing.id);
      onDeleted(editing);
    } catch (err) {
      setConfirmDelete(false);
      setErrors({ form: errorText(err) });
    }
  }

  const categoryItems = Object.fromEntries(categories.map((c) => [c.id, c.name]));

  return (
    <form onSubmit={save} className="flex min-h-0 flex-1 flex-col" noValidate>
      <SheetHeader className="border-b px-6 py-5">
        <SheetTitle className="text-lg">
          {isNew ? "New product" : `Edit ${start.name}`}
        </SheetTitle>
        <SheetDescription>
          {isNew
            ? "Kiosks show it as soon as you save, if it's on sale."
            : "Changes reach the kiosks a few seconds after you save."}
        </SheetDescription>
      </SheetHeader>

      <div className="flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto px-6 py-5">
        <PhotoDrop
          image={draft.image}
          categoryId={draft.categoryId}
          error={errors.image}
          onChange={(image, error) => {
            setDraft((d) => ({ ...d, image }));
            setErrors((e) => ({ ...e, image: error }));
          }}
        />

        <Field id="name" label="Name" error={errors.name}>
          <Input
            id="name"
            value={draft.name}
            onChange={(e) => set("name", e.target.value)}
            aria-invalid={!!errors.name}
            autoFocus={isNew}
            maxLength={80}
          />
        </Field>

        <Field id="detail" label="Detail" hint="A short line under the name, like “800 g, rye starter”" error={errors.detail}>
          <Input
            id="detail"
            value={draft.detail}
            onChange={(e) => set("detail", e.target.value)}
            aria-invalid={!!errors.detail}
            maxLength={120}
          />
        </Field>

        <div className="grid grid-cols-2 gap-4">
          <Field id="category" label="Category" error={errors.categoryId}>
            <Select
              items={categoryItems}
              value={draft.categoryId}
              onValueChange={(v) => v && set("categoryId", v)}
            >
              <SelectTrigger id="category" className="w-full" aria-invalid={!!errors.categoryId}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {categories.map((c) => (
                  <SelectItem key={c.id} value={c.id}>
                    {c.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field id="price" label="Price" error={errors.priceCents}>
            <div className="relative">
              <span className="pointer-events-none absolute inset-y-0 left-2.5 flex items-center text-muted-foreground">
                $
              </span>
              <Input
                id="price"
                inputMode="decimal"
                placeholder="0.00"
                value={price}
                onChange={(e) => {
                  setPrice(e.target.value);
                  setErrors((er) => ({ ...er, priceCents: undefined }));
                }}
                aria-invalid={!!errors.priceCents}
                className="pl-6 tabular-nums"
              />
            </div>
          </Field>
        </div>

        <Field id="barcode" label="Barcode" hint="Optional. The 8 or 13 digits under the bars." error={errors.barcode}>
          <Input
            id="barcode"
            inputMode="numeric"
            value={draft.barcode}
            onChange={(e) => set("barcode", e.target.value.replace(/\D/g, ""))}
            aria-invalid={!!errors.barcode}
            maxLength={13}
            className="font-mono tabular-nums"
          />
        </Field>

        <label className="flex items-center justify-between gap-4 rounded-lg border px-4 py-3">
          <span className="flex flex-col">
            <span className="text-sm font-medium">On sale</span>
            <span className="text-sm text-muted-foreground">
              Off hides it on the kiosks without deleting it.
            </span>
          </span>
          <Switch checked={draft.onSale} onCheckedChange={(on) => set("onSale", on)} />
        </label>

        {errors.form && (
          <p role="alert" className="text-sm text-destructive">
            {errors.form}
          </p>
        )}
      </div>

      <SheetFooter className="flex-row items-center border-t px-6 py-4">
        {!isNew && (
          <Button
            type="button"
            variant="ghost"
            className="mr-auto text-destructive hover:text-destructive"
            onClick={() => setConfirmDelete(true)}
          >
            Delete
          </Button>
        )}
        <Button type="button" variant="outline" onClick={onClose} className={isNew ? "ml-auto" : ""}>
          Cancel
        </Button>
        <Button type="submit" disabled={saving}>
          {saving && <Spinner data-icon="inline-start" />}
          {isNew ? "Add product" : "Save changes"}
        </Button>
      </SheetFooter>

      <AlertDialog open={confirmDelete} onOpenChange={setConfirmDelete}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete {start.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              It disappears from every kiosk. To hide it for a while instead,
              turn off On sale.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Keep it</AlertDialogCancel>
            <AlertDialogAction variant="destructive" onClick={remove}>
              Delete product
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </form>
  );
}

function Field({
  id,
  label,
  hint,
  error,
  children,
}: {
  id: string;
  label: string;
  hint?: string;
  error?: string;
  children: React.ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      {children}
      {error ? (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      ) : (
        hint && <p className="text-sm text-muted-foreground">{hint}</p>
      )}
    </div>
  );
}
