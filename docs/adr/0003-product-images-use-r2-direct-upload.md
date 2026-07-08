# ADR 0003: Product Images Use R2 Direct Upload

## Status

Accepted

## Context

TrendMerch product pages need customer-facing product images from the first usable catalog workflow. The earlier catalog plan deferred backend-managed object storage and treated product images as plain URLs, but that would make the first admin workflow depend on manually hosted image URLs or a later migration of image records.

The frontend will be a separate Next.js application. Admin users need a practical way to add product images without sending large files through the API server.

## Decision

Use Cloudflare R2 for Product Image storage from day one.

The backend will authorize admin image operations and issue signed upload URLs. The admin frontend will upload image files directly to R2 using those signed URLs. The signed upload response will include the R2 `object_key`, direct `upload_url`, backend-constructed `public_url`, and expiry time. After upload, the backend will store Product Image metadata, including the product relationship, R2 object key, public URL, image type, alt text, sort order, and primary-image flag.

Product Image records will store both `object_key` and `url`. The `object_key` is the internal storage identifier used for ownership, cleanup, and replacement. The `url` is the customer-facing image URL returned by catalog APIs.

R2 object keys for product images will be product-scoped and UUID-based: `products/<product-id>/<image-id-or-random-id>.<ext>`. Product slugs will not be used in object keys because slugs can change.

The first upload contract will allow JPEG, PNG, WebP, and GIF product images. The admin frontend is expected to convert most product images client-side to WebP before upload, but the backend will still validate the declared content type before issuing a signed upload URL. Product image uploads will be limited to 5 MB per image.

Product Image `image_type` values will start as `mockup`, `flatlay`, `lifestyle`, and `artwork`. Size charts remain a separate catalog concept rather than a Product Image type.

The API server will not receive and stream normal product image files itself in the first implementation. Image resizing and advanced media processing remain deferred until product usage proves the need.

Product Image records will be created after the frontend successfully uploads the image to R2. The first implementation will not create pending image rows before upload. If an upload succeeds but metadata creation is abandoned or fails, the orphaned R2 object will be handled by later cleanup tooling or manual maintenance. Deleting a Product Image record will delete the database record only in the first implementation; immediate deletion of the underlying R2 object is deferred to later cleanup tooling or manual maintenance.

Each product will have at most one primary image. When an admin creates or updates a Product Image with `is_primary = true`, the backend will unset `is_primary` on the product's other images in the same operation. If the first image for a product is created without an explicit primary image, the backend may make it primary automatically.

## Consequences

Benefits:

- product catalog data can include real image records from the first admin workflow
- the API server avoids handling large multipart image upload traffic
- the admin frontend gets a scalable upload path while backend authorization remains centralized
- public catalog responses can expose stable image metadata instead of temporary plain URLs

Costs:

- local development and deployment need R2-compatible storage configuration
- image upload becomes a two-step workflow: request signed URL, then create/update metadata after upload
- cleanup of orphaned R2 objects needs explicit handling or a later maintenance job

## Alternatives Considered

### Plain image URLs

This is simpler initially, but it pushes image hosting and URL correctness outside the backend workflow. It also creates avoidable migration work once object storage is introduced.

### API server receives multipart files and uploads to R2

This centralizes upload behavior but sends large image traffic through the API server, increasing load and complexity before there is a clear need.

### Store images in the database

This keeps image data close to catalog records but is a poor fit for product media delivery and would make the database responsible for large binary assets.
