import type { Product, ProductCategory } from "../api/client";
import { productCategoryValues } from "../api/client";

// The ID of a category's group in the product list, for example "trans-and-savings-accounts".
export function categoryAnchor(category: ProductCategory): string {
  return category.toLowerCase().replaceAll("_", "-");
}

// The file name of a category's photo in the brand directory, for example "category-term-deposits.webp".
export function categoryPhoto(category: ProductCategory): string {
  return `category-${categoryAnchor(category)}.webp`;
}

export type CategoryGroup = { category: ProductCategory; products: Product[] };

const byName = new Intl.Collator("en-AU");

// The groups follow the order of the categories in the CDS, which the site API document defines, and only a category
// with a product has a group. Within a group, the products are ordered by name.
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
