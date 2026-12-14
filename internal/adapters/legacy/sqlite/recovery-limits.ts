export const logicalRequestMaximumBytes=10*1024*1024;
// The same package must fit inside {preview_hash,import_bundle} without rewriting it.
export const logicalBundleMaximumBytes=logicalRequestMaximumBytes-1024;
