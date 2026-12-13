import type { Product, ProductCategory } from "../api/client";
import { productCategoryValues } from "../api/client";

export function categoryAnchor(category: ProductCategory): string {
  return category.toLowerCase().replaceAll("_", "-");
}

export function categoryPhoto(category: ProductCategory): string {
  return `category-${categoryAnchor(category)}.webp`;
}

export type CategoryGroup = { category: ProductCategory; products: Product[] };

const byName = new Intl.Collator("en-AU");

export function groupByCategory(products: readonly Product[]): CategoryGroup[] {
  return productCategoryValues.flatMap((category) => {
    const inCategory = products
      .filter((product) => product.productCategory === category)
      .toSorted((a, b) => byName.compare(a.name, b.name));
    return inCategory.length > 0 ? [{ category, products: inCategory }] : [];
  });
}

export function productCount(count: number): string {
  return count === 1 ? "1 product" : `${count} products`;
}
