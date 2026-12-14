// Validates layouts against schema/layout.schema.json, the same file the
// firmware docs and the Go tests use, so the editor can't drift from it.
import Ajv2020 from 'ajv/dist/2020';
import schema from '../../../../schema/layout.schema.json';
import type { Layout } from './types';

const ajv = new Ajv2020({ allErrors: true, strict: false });
const check = ajv.compile(schema);

/** Returns the schema errors as readable lines; empty when the layout is valid. */
export function schemaErrors(layout: Layout): string[] {
  if (check(layout)) return [];
  return (check.errors ?? []).map((e) => `${e.instancePath || '/'} ${e.message ?? ''}`.trim());
}
