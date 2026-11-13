# TrendMerch R2 media

Production configuration:

| Setting | Value |
| --- | --- |
| Bucket | `trendmerch` |
| Storage class | Standard |
| Public custom domain | `https://media.trendmerchbd.com` |
| Production storefront origin | `https://www.trendmerchbd.com` |
| Additional deployment origin | `https://trendmerch-web.vercel.app` |
| R2 region/signing region | `auto` |
| Signed upload lifetime | `15m` |

The bucket contains publicly readable storefront media. The application authorizes uploads, issues a signed PUT URL, and lets the browser upload directly to the R2 S3 endpoint. It saves image metadata only after the upload succeeds. The public custom domain serves images; it is not the S3 upload endpoint.

## Bucket permissions and CORS

Keep the R2 managed development URL disabled. Connect `media.trendmerchbd.com` through the bucket's Custom Domains setting and wait for Active status. A 403 at the domain root is not an object-read test: R2 does not provide a public bucket listing there.

Use an R2 Object Read & Write token scoped only to bucket `trendmerch`. The application needs its **Access Key ID** and **Secret Access Key**, not the separate API token value. Store signing credentials only in Heroku config vars.

Bucket CORS policy:

```json
[
  {
    "AllowedOrigins": [
      "https://www.trendmerchbd.com",
      "https://trendmerch-web.vercel.app"
    ],
    "AllowedMethods": ["GET", "HEAD", "PUT"],
    "AllowedHeaders": ["Content-Type"],
    "ExposeHeaders": ["ETag"],
    "MaxAgeSeconds": 3600
  }
]
```

When adding a storefront custom domain, add its exact origin to this policy and to Heroku's `CORS_ALLOWED_ORIGINS`. A frontend origin belongs in these lists; the media hostname does not need to be its own allowed origin. Avoid broad wildcard origins for uploads.

The copyable policy is versioned at [`deploy/r2-cors.json`](../deploy/r2-cors.json). Object Read & Write credentials cannot manage bucket CORS; change this policy through Cloudflare's bucket Settings page or a separately authorized management credential.

Check all configured storefront origins after each domain change:

```bash
python3 scripts/check-r2-cors.py --endpoint "$R2_ENDPOINT_URL"
```

The check sends OPTIONS requests only and returns non-zero if any origin, PUT method or Content-Type header is denied. It neither uploads an image nor needs the R2 secret key.

Sources: [Cloudflare CORS](https://developers.cloudflare.com/r2/buckets/cors/), [R2 token permissions](https://developers.cloudflare.com/r2/api/tokens/), [public custom domains](https://developers.cloudflare.com/r2/buckets/public-buckets/).

## Heroku config vars

```dotenv
R2_ACCOUNT_ID=<Cloudflare account ID>
R2_ENDPOINT_URL=https://<account ID>.r2.cloudflarestorage.com
R2_ACCESS_KEY_ID=<bucket-scoped S3 access key ID>
R2_SECRET_ACCESS_KEY=<S3 secret access key>
R2_BUCKET=trendmerch
R2_PUBLIC_BASE_URL=https://media.trendmerchbd.com
R2_REGION=auto
R2_PRESIGN_TTL=15m
```

These settings use a normal bucket with the default jurisdiction. Jurisdiction-specific buckets require the corresponding endpoint supplied by Cloudflare. A config-var update restarts the Heroku API. Missing R2 config leaves upload URL endpoints unavailable even if other API endpoints remain healthy.

The frontend's `next.config.ts` allows remote image optimization from `media.trendmerchbd.com` over HTTPS. No R2 credentials belong in Vercel or the client bundle.

## Acceptance check

Initially verified on 1 November 2026 from `https://trendmerch-web.vercel.app` using a temporary PNG and the production Go image signer:

- A signed PUT URL was generated for bucket `trendmerch`.
- Upload preflight allowed the exact storefront origin, PUT and Content-Type.
- R2 accepted the signed upload and returned the expected CORS header.
- The custom domain returned the same PNG bytes with the correct image content type.
- The deployed Vercel image optimizer accepted the uploaded image.
- The temporary test object was deleted using its exact object key; no catalogue record was created.

This checks the storage/network path. To verify the complete admin workflow, upload a real image through the admin panel and confirm its metadata is saved and the image appears on the intended page.

A later upload from `https://www.trendmerchbd.com` reproduced a preflight rejection on both R2 and the API while the Vercel origin still passed. Heroku's allowed origins were updated to include www. Apply the versioned bucket policy in Cloudflare and rerun the preflight check before treating the custom domain as verified.
