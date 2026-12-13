import fontList from "../fonts.json" with { type: "json" };

export interface Font {
  package: string;
  family: string;
}

// services/dataholder/internal/adapter/branddir/tokens.go has the same families.
export const fonts: Font[] = fontList;
