"use client";

import {
  ExternalLinkIcon,
  ImageIcon,
  Loader2Icon,
  UploadIcon,
  XIcon,
} from "lucide-react";
import { useEffect, useId, useMemo, useRef, useState } from "react";
import { useRouter } from "next/navigation";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  createProductImageAction,
  deleteProductImageAction,
  requestProductImageUploadURLAction,
  updateProductImageAction,
} from "@/features/catalog/actions/catalog-actions";
import {
  nextProductImageSortOrder,
  prepareProductImageUpload,
  PRODUCT_IMAGE_MAX_LONG_EDGE,
  PRODUCT_IMAGE_MAX_UPLOAD_BYTES,
  PRODUCT_IMAGE_WEBP_QUALITY,
  sortProductImages,
} from "@/features/catalog/image-upload";
import {
  PRODUCT_IMAGE_TYPES,
  productImageTypeLabels,
  type ProductImage,
  type ProductImageType,
} from "@/lib/domain/catalog";
import { cn } from "@/lib/utils";

type UploadStep =
  "optimizing" | "requesting" | "uploading" | "saving" | "done" | "failed";

type UploadItem = {
  id: string;
  filename: string;
  step: UploadStep;
  message?: string;
};

type CardMessage = {
  tone: "success" | "error";
  text: string;
};

const selectClassName =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm outline-none transition-colors focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50";

const uploadStepLabels: Record<UploadStep, string> = {
  optimizing: "Optimizing image…",
  requesting: "Requesting upload URL…",
  uploading: "Uploading to storage…",
  saving: "Saving metadata…",
  done: "Uploaded",
  failed: "Failed",
};

export function ProductImageManager({
  productId,
  productName,
  initialImages,
}: {
  productId: string;
  productName: string;
  initialImages: ProductImage[];
}) {
  const router = useRouter();
  const fileInputId = useId();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [images, setImages] = useState(() => sortProductImages(initialImages));
  const [uploadItems, setUploadItems] = useState<UploadItem[]>([]);
  const [isUploading, setIsUploading] = useState(false);
  const [previewImage, setPreviewImage] = useState<ProductImage | null>(null);

  const hasPrimaryImage = images.some((image) => image.is_primary);

  const helperText = useMemo(() => {
    const maxMb = PRODUCT_IMAGE_MAX_UPLOAD_BYTES / (1024 * 1024);
    const qualityPercent = Math.round(PRODUCT_IMAGE_WEBP_QUALITY * 100);

    return `JPEG, PNG, and WebP files are optimized to WebP (${qualityPercent}% quality, max ${PRODUCT_IMAGE_MAX_LONG_EDGE}px long edge). GIF uploads unchanged. Max ${maxMb} MB per file.`;
  }, []);

  async function handleFileSelection(
    event: React.ChangeEvent<HTMLInputElement>,
  ) {
    const files = Array.from(event.target.files ?? []);

    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }

    if (files.length === 0 || isUploading) {
      return;
    }

    setIsUploading(true);

    let workingImages = images;

    for (const file of files) {
      const uploadId = createUploadId();
      addUploadItem({
        id: uploadId,
        filename: file.name,
        step: "optimizing",
      });

      try {
        const prepared = await prepareProductImageUpload(file);
        updateUploadItem(uploadId, {
          filename: prepared.filename,
          step: "requesting",
          message: prepared.wasConverted
            ? "Converted to WebP."
            : "GIF kept unchanged.",
        });

        const uploadURLResult = await requestProductImageUploadURLAction(
          productId,
          {
            filename: prepared.filename,
            content_type: prepared.contentType,
            content_length: prepared.contentLength,
          },
        );

        if (!uploadURLResult.ok) {
          const storageMessage =
            uploadURLResult.status === 503
              ? "Image storage is not configured on the API. Existing image metadata can still be managed, but new uploads require R2 configuration."
              : uploadURLResult.message;
          throw new Error(storageMessage);
        }

        updateUploadItem(uploadId, { step: "uploading" });

        const storageResponse = await fetch(uploadURLResult.data.upload_url, {
          method: "PUT",
          headers: {
            "Content-Type": prepared.blob.type,
          },
          body: prepared.blob,
        });

        if (!storageResponse.ok) {
          throw new Error(`R2 upload failed (${storageResponse.status}).`);
        }

        updateUploadItem(uploadId, { step: "saving" });

        const metadataResult = await createProductImageAction(productId, {
          object_key: uploadURLResult.data.object_key,
          url: uploadURLResult.data.public_url,
          alt_text: productName,
          image_type: "mockup",
          sort_order: nextProductImageSortOrder(workingImages),
          is_primary: workingImages.length === 0,
        });

        if (!metadataResult.ok) {
          throw new Error(
            `${metadataResult.message} The file may be uploaded but not attached to this product.`,
          );
        }

        workingImages = sortProductImages([
          ...workingImages,
          metadataResult.data,
        ]);
        setImages(workingImages);
        updateUploadItem(uploadId, { step: "done", message: "Ready to use." });
      } catch (error) {
        updateUploadItem(uploadId, {
          step: "failed",
          message:
            error instanceof Error ? error.message : "Could not upload image.",
        });
      }
    }

    setIsUploading(false);
    router.refresh();
  }

  function addUploadItem(item: UploadItem) {
    setUploadItems((current) => [item, ...current]);
  }

  function updateUploadItem(id: string, patch: Partial<UploadItem>) {
    setUploadItems((current) =>
      current.map((item) => (item.id === id ? { ...item, ...patch } : item)),
    );
  }

  function replaceImage(image: ProductImage) {
    setImages((current) =>
      sortProductImages(
        current.map((existing) =>
          existing.id === image.id ? image : existing,
        ),
      ),
    );
  }

  function markPrimary(image: ProductImage) {
    setImages((current) =>
      sortProductImages(
        current.map((existing) =>
          existing.id === image.id
            ? { ...image, is_primary: true }
            : { ...existing, is_primary: false },
        ),
      ),
    );
  }

  function removeImage(imageId: string) {
    setImages((current) => current.filter((image) => image.id !== imageId));
  }

  return (
    <div className="grid gap-5">
      <div className="flex flex-col gap-4 rounded-lg border border-dashed p-4 sm:flex-row sm:items-center sm:justify-between">
        <div className="space-y-1.5">
          <Label htmlFor={fileInputId}>Upload product images</Label>
          <p className="max-w-2xl text-sm text-muted-foreground">
            {helperText}
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Input
            ref={fileInputRef}
            id={fileInputId}
            type="file"
            accept="image/jpeg,image/png,image/webp,image/gif"
            multiple
            disabled={isUploading}
            onChange={handleFileSelection}
            className="max-w-64"
          />
          <UploadIcon
            className="hidden size-5 text-muted-foreground sm:block"
            aria-hidden
          />
        </div>
      </div>

      {uploadItems.length > 0 && (
        <div className="grid gap-2" aria-live="polite">
          {uploadItems.map((item) => (
            <UploadStatusRow key={item.id} item={item} />
          ))}
        </div>
      )}

      {images.length > 0 && !hasPrimaryImage && (
        <p className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
          No primary image selected. Choose one image as the storefront hero.
        </p>
      )}

      {images.length === 0 ? (
        <div className="grid place-items-center rounded-lg border bg-muted/30 px-4 py-10 text-center">
          <div className="grid max-w-sm gap-2">
            <ImageIcon
              className="mx-auto size-9 text-muted-foreground"
              aria-hidden
            />
            <p className="font-medium">No product images yet</p>
            <p className="text-sm text-muted-foreground">
              Upload mockups, flatlays, lifestyle shots, or artwork after
              creating the product.
            </p>
          </div>
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {images.map((image) => (
            <ProductImageCard
              key={image.id}
              productId={productId}
              productName={productName}
              image={image}
              onPreview={setPreviewImage}
              onReplace={replaceImage}
              onSetPrimary={markPrimary}
              onDelete={removeImage}
            />
          ))}
        </div>
      )}

      {previewImage && (
        <ImagePreviewModal
          image={previewImage}
          productName={productName}
          onClose={() => setPreviewImage(null)}
        />
      )}
    </div>
  );
}

function UploadStatusRow({ item }: { item: UploadItem }) {
  const isPending = !["done", "failed"].includes(item.step);

  return (
    <div
      className={cn(
        "flex items-start justify-between gap-3 rounded-md border px-3 py-2 text-sm",
        item.step === "failed"
          ? "border-destructive/30 bg-destructive/5 text-destructive"
          : "bg-muted/30",
      )}
    >
      <div className="min-w-0">
        <p className="truncate font-medium">{item.filename}</p>
        <p className="text-muted-foreground">
          {item.message ?? uploadStepLabels[item.step]}
        </p>
      </div>
      <div className="flex shrink-0 items-center gap-2">
        {isPending && (
          <Loader2Icon className="size-4 animate-spin" aria-hidden />
        )}
        <Badge variant={item.step === "failed" ? "destructive" : "secondary"}>
          {uploadStepLabels[item.step]}
        </Badge>
      </div>
    </div>
  );
}

function ProductImageCard({
  productId,
  productName,
  image,
  onPreview,
  onReplace,
  onSetPrimary,
  onDelete,
}: {
  productId: string;
  productName: string;
  image: ProductImage;
  onPreview: (image: ProductImage) => void;
  onReplace: (image: ProductImage) => void;
  onSetPrimary: (image: ProductImage) => void;
  onDelete: (imageId: string) => void;
}) {
  const [altText, setAltText] = useState(image.alt_text ?? "");
  const [imageType, setImageType] = useState<ProductImageType>(
    image.image_type,
  );
  const [sortOrder, setSortOrder] = useState(String(image.sort_order));
  const [pendingAction, setPendingAction] = useState<
    "save" | "primary" | "delete" | null
  >(null);
  const [message, setMessage] = useState<CardMessage | null>(null);

  const thumbnailAlt = image.alt_text || productName;
  const isPending = pendingAction !== null;

  async function handleSave() {
    const parsedSortOrder = Number(sortOrder);

    if (!Number.isInteger(parsedSortOrder) || parsedSortOrder < 0) {
      setMessage({
        tone: "error",
        text: "Sort order must be a non-negative integer.",
      });
      return;
    }

    setPendingAction("save");
    setMessage(null);

    const result = await updateProductImageAction(productId, image.id, {
      alt_text: altText,
      image_type: imageType,
      sort_order: parsedSortOrder,
    });

    if (result.ok) {
      onReplace(result.data);
      setMessage({ tone: "success", text: "Image metadata saved." });
    } else {
      setMessage({ tone: "error", text: result.message });
    }

    setPendingAction(null);
  }

  async function handleSetPrimary() {
    setPendingAction("primary");
    setMessage(null);

    const result = await updateProductImageAction(productId, image.id, {
      is_primary: true,
    });

    if (result.ok) {
      onSetPrimary(result.data);
      setMessage({ tone: "success", text: "Primary image updated." });
    } else {
      setMessage({ tone: "error", text: result.message });
    }

    setPendingAction(null);
  }

  async function handleDelete() {
    const confirmation = image.is_primary
      ? "Delete this primary image record? The uploaded file may remain in storage until cleanup runs. Choose another primary image afterward."
      : "Delete this image record? The uploaded file may remain in storage until cleanup runs.";

    if (!window.confirm(confirmation)) {
      return;
    }

    setPendingAction("delete");
    setMessage(null);

    const result = await deleteProductImageAction(productId, image.id);

    if (result.ok) {
      onDelete(image.id);
    } else {
      setMessage({ tone: "error", text: result.message });
      setPendingAction(null);
    }
  }

  return (
    <article className="overflow-hidden rounded-lg border bg-card">
      <button
        type="button"
        className="group relative block aspect-square w-full overflow-hidden bg-muted text-left focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        onClick={() => onPreview(image)}
        aria-label={`Preview image for ${productName}`}
      >
        {/* eslint-disable-next-line @next/next/no-img-element -- Admin R2 URLs are backend-defined and may vary by environment. */}
        <img
          src={image.url}
          alt={thumbnailAlt}
          className="h-full w-full object-cover transition-transform group-hover:scale-[1.02]"
        />
        <span className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/60 to-transparent px-3 py-2 text-xs font-medium text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100">
          Preview
        </span>
        {image.is_primary && (
          <Badge className="absolute left-3 top-3">Primary</Badge>
        )}
      </button>

      <div className="grid gap-3 p-3">
        <div className="grid gap-3 sm:grid-cols-2">
          <div className="grid gap-1.5">
            <Label htmlFor={`image-type-${image.id}`}>Type</Label>
            <select
              id={`image-type-${image.id}`}
              value={imageType}
              onChange={(event) =>
                setImageType(event.target.value as ProductImageType)
              }
              disabled={isPending}
              className={selectClassName}
            >
              {PRODUCT_IMAGE_TYPES.map((type) => (
                <option key={type} value={type}>
                  {productImageTypeLabels[type]}
                </option>
              ))}
            </select>
          </div>

          <div className="grid gap-1.5">
            <Label htmlFor={`sort-order-${image.id}`}>Sort order</Label>
            <Input
              id={`sort-order-${image.id}`}
              type="number"
              min="0"
              step="1"
              value={sortOrder}
              disabled={isPending}
              onChange={(event) => setSortOrder(event.target.value)}
            />
          </div>
        </div>

        <div className="grid gap-1.5">
          <Label htmlFor={`alt-text-${image.id}`}>Alt text</Label>
          <Input
            id={`alt-text-${image.id}`}
            value={altText}
            disabled={isPending}
            onChange={(event) => setAltText(event.target.value)}
            placeholder={productName}
          />
        </div>

        {message && (
          <p
            className={cn(
              "rounded-md px-2 py-1 text-sm",
              message.tone === "success"
                ? "bg-emerald-50 text-emerald-950"
                : "bg-destructive/10 text-destructive",
            )}
          >
            {message.text}
          </p>
        )}

        <div className="flex flex-wrap items-center gap-2">
          <Button size="sm" onClick={handleSave} disabled={isPending}>
            {pendingAction === "save" && (
              <Loader2Icon className="animate-spin" />
            )}
            Save
          </Button>
          {!image.is_primary && (
            <Button
              size="sm"
              variant="outline"
              onClick={handleSetPrimary}
              disabled={isPending}
            >
              {pendingAction === "primary" && (
                <Loader2Icon className="animate-spin" />
              )}
              Set primary
            </Button>
          )}
          <Button
            size="sm"
            variant="outline"
            render={<a href={image.url} target="_blank" rel="noreferrer" />}
          >
            <ExternalLinkIcon aria-hidden />
            Open image
          </Button>
          <Button
            size="sm"
            variant="destructive"
            onClick={handleDelete}
            disabled={isPending}
          >
            {pendingAction === "delete" && (
              <Loader2Icon className="animate-spin" />
            )}
            Delete
          </Button>
        </div>
      </div>
    </article>
  );
}

function ImagePreviewModal({
  image,
  productName,
  onClose,
}: {
  image: ProductImage;
  productName: string;
  onClose: () => void;
}) {
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onClose();
      }
    }

    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [onClose]);

  const altText = image.alt_text || productName;

  return (
    <div
      className="fixed inset-0 z-50 grid place-items-center bg-black/70 p-4"
      onClick={onClose}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="product-image-preview-title"
        className="grid max-h-[90vh] w-full max-w-5xl overflow-hidden rounded-xl border bg-background shadow-xl"
        onClick={(event) => event.stopPropagation()}
      >
        <div className="flex items-center justify-between gap-3 border-b px-4 py-3">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <h2
                id="product-image-preview-title"
                className="truncate font-semibold"
              >
                {productName}
              </h2>
              <Badge variant="secondary">
                {productImageTypeLabels[image.image_type]}
              </Badge>
              {image.is_primary && <Badge>Primary</Badge>}
            </div>
            <p className="truncate text-sm text-muted-foreground">{altText}</p>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            onClick={onClose}
            aria-label="Close image preview"
          >
            <XIcon aria-hidden />
          </Button>
        </div>

        <div className="grid min-h-0 gap-3 p-4">
          <div className="grid min-h-0 place-items-center overflow-auto rounded-lg bg-muted/40">
            {/* eslint-disable-next-line @next/next/no-img-element -- Admin R2 URLs are backend-defined and may vary by environment. */}
            <img
              src={image.url}
              alt={altText}
              className="max-h-[65vh] w-auto max-w-full object-contain"
            />
          </div>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-sm text-muted-foreground">{altText}</p>
            <Button
              variant="outline"
              render={<a href={image.url} target="_blank" rel="noreferrer" />}
            >
              <ExternalLinkIcon aria-hidden />
              Open original
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}

function createUploadId() {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }

  return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}
