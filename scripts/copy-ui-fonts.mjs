import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const projectRoot = fileURLToPath(new URL('../', import.meta.url));
const fontPackages = ['manrope', 'hind-siliguri'];

for (const font of fontPackages) {
  const source = join(projectRoot, 'node_modules', '@fontsource', font);
  const destination = join(projectRoot, 'static', 'fonts', font);
  mkdirSync(destination, { recursive: true });
  cpSync(join(source, 'index.css'), join(destination, 'index.css'));
  cpSync(join(source, 'files'), join(destination, 'files'), { recursive: true, force: true });
}
