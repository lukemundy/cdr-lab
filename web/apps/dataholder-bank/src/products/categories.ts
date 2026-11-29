import type { Product, ProductCategory } from "../api/client";
import { productCategoryValues } from "../api/client";

// The ID of the group of a category in the product list, for example "trans-and-savings-accounts".
export function categoryAnchor(category: ProductCategory): string {
  return category.toLowerCase().replaceAll("_", "-");
}

// The file name of the photo of a category in the brand directory, for example "category-term-deposits.webp".
export function categoryPhoto(category: ProductCategory): string {
  return `category-${categoryAnchor(category)}.webp`;
}

export type CategoryGroup = { category: ProductCategory; products: Product[] };

const byName = new Intl.Collator("en-AU");

// The groups are in the order of the categories in the CDS, which the site API document gives, and only a category
// with a product has a group. In a group, the products are in the order of their names.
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
