import { useState } from "react";
import { ArrowDownIcon, ArrowUpIcon, Trash2Icon } from "lucide-react";

import type { Category } from "@bindings/openssc/catalog";
import { Service as Products } from "@bindings/openssc/dashboard/products";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

import { errorText, fieldError } from "./format";

export function CategoriesDialog({
  open,
  onOpenChange,
  categories,
  productCounts,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  categories: Category[];
  productCounts: Map<string, number>;
}) {
  const [newName, setNewName] = useState("");
  const [error, setError] = useState<string | null>(null);

  async function run(action: Promise<unknown>) {
    try {
      await action;
      setError(null);
      return true;
    } catch (err) {
      setError(fieldError(err)?.message ?? errorText(err));
      return false;
    }
  }

  function rename(c: Category, name: string) {
    if (name.trim() && name.trim() !== c.name) {
      run(Products.SaveCategory({ ...c, name }));
    }
  }

  // The whole order is sent at once, so the kiosks never see it half done.
  function move(index: number, by: -1 | 1) {
    const ids = categories.map((c) => c.id);
    [ids[index], ids[index + by]] = [ids[index + by], ids[index]];
    run(Products.ReorderCategories(ids));
  }

  async function add(e: React.FormEvent) {
    e.preventDefault();
    if (!newName.trim()) return;
    const position = Math.max(-1, ...categories.map((c) => c.position)) + 1;
    if (await run(Products.SaveCategory({ id: "", name: newName, position }))) {
      setNewName("");
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Categories</DialogTitle>
          <DialogDescription>
            The sections customers browse on the kiosk, in this order.
          </DialogDescription>
        </DialogHeader>

        <ul className="flex flex-col gap-2">
          {categories.map((c, i) => {
            const count = productCounts.get(c.id) ?? 0;
            return (
              <li key={c.id} className="flex items-center gap-1.5">
                <Input
                  defaultValue={c.name}
                  aria-label={`Name of ${c.name}`}
                  onBlur={(e) => rename(c, e.target.value)}
                  onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
                  maxLength={40}
                />
                <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                  {count} {count === 1 ? "product" : "products"}
                </span>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  disabled={i === 0}
                  onClick={() => move(i, -1)}
                  aria-label={`Move ${c.name} up`}
                >
                  <ArrowUpIcon />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  disabled={i === categories.length - 1}
                  onClick={() => move(i, 1)}
                  aria-label={`Move ${c.name} down`}
                >
                  <ArrowDownIcon />
                </Button>
                {count > 0 ? (
                  <Tooltip>
                    <TooltipTrigger
                      render={<span tabIndex={0} className="rounded-md outline-none focus-visible:ring-3 focus-visible:ring-ring/50" />}
                    >
                      <Button variant="ghost" size="icon-sm" disabled aria-label={`Delete ${c.name}`}>
                        <Trash2Icon />
                      </Button>
                    </TooltipTrigger>
                    <TooltipContent>Move or delete its products first</TooltipContent>
                  </Tooltip>
                ) : (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="text-destructive hover:text-destructive"
                    onClick={() => run(Products.DeleteCategory(c.id))}
                    aria-label={`Delete ${c.name}`}
                  >
                    <Trash2Icon />
                  </Button>
                )}
              </li>
            );
          })}
        </ul>

        <form onSubmit={add} className="flex gap-2 border-t pt-4">
          <Input
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            placeholder="New category"
            aria-label="New category name"
            maxLength={40}
          />
          <Button type="submit" variant="secondary" disabled={!newName.trim()}>
            Add
          </Button>
        </form>

        {error && (
          <p role="alert" className="text-sm text-destructive">
            {error}
          </p>
        )}
      </DialogContent>
    </Dialog>
  );
}
