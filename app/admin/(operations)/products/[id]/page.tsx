import { ChevronLeftIcon } from "lucide-react";
import Link from "next/link";
import { notFound } from "next/navigation";

import { PageHeader } from "@/components/admin/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { updateProductAction } from "@/features/catalog/actions/catalog-actions";
import { DeleteProductButton } from "@/features/catalog/components/delete-product-button";
import { ProductForm } from "@/features/catalog/components/product-form";
import { ProductImageManager } from "@/features/catalog/components/product-image-manager";
import { ProductOptionsManager } from "@/features/catalog/components/product-options-manager";
import { GeneratedVariantsTable } from "@/features/catalog/components/generated-variants-table";
import { getProduct, listCategories } from "@/lib/api/catalog";
import { requireAdminToken } from "@/lib/auth/session";

type ProductDetailPageProps = {
  params: Promise<{ id: string }>;
};

export default async function ProductDetailPage({
  params,
}: ProductDetailPageProps) {
  const { id } = await params;
  const token = await requireAdminToken();

  // Fetch product detail and categories
  const [product, categories] = await Promise.all([
    getProduct(token, id).catch(() => null),
    listCategories(token).catch(() => []),
  ]);

  if (!product) {
    notFound();
  }

  const updateAction = updateProductAction.bind(null, id);

  return (
    <>
      <PageHeader
        title={product.name}
        description="Manage the product configurations, basic attributes, and variants."
        actions={
          <div className="flex items-center gap-3">
            <Button variant="outline" render={<Link href="/admin/products" />}>
              <ChevronLeftIcon aria-hidden />
              Back
            </Button>
            <DeleteProductButton productId={product.id} />
          </div>
        }
      />

      <div className="grid gap-6 p-4 sm:p-6 lg:grid-cols-3">
        {/* Merchandising + variant management section (takes 2 cols on lg) */}
        <div className="lg:col-span-2 space-y-6">
          <Card className="rounded-md">
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Product Images
              </CardTitle>
            </CardHeader>
            <CardContent className="pt-6">
              <ProductImageManager
                productId={product.id}
                productName={product.name}
                initialImages={product.images ?? []}
              />
            </CardContent>
          </Card>

          <Card className="rounded-md">
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Options & auto-generated variants
              </CardTitle>
            </CardHeader>
            <CardContent className="pt-6">
              <div className="space-y-6">
                <ProductOptionsManager productId={product.id} options={product.options ?? []} />
                <GeneratedVariantsTable variants={product.variants ?? []} />
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Product Details Section (takes 1 col on lg) */}
        <div>
          <Card className="rounded-md">
            <CardHeader className="border-b pb-4">
              <CardTitle className="text-base font-semibold">
                Product Details
              </CardTitle>
            </CardHeader>
            <CardContent className="pt-6">
              <ProductForm
                action={updateAction}
                categories={categories}
                product={product}
                mode="edit"
              />
            </CardContent>
          </Card>
        </div>
      </div>
    </>
  );
}
