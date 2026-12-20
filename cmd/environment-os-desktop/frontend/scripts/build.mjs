import { access, readFile } from 'node:fs/promises';
import { resolve } from 'node:path';

const root = resolve('dist');
const required = ['index.html', 'app.css', 'app.js'];
for (const file of required) {
  await access(resolve(root, file));
}
const html = await readFile(resolve(root, 'index.html'), 'utf8');
if (!html.includes('/app.css') || !html.includes('/app.js')) {
  throw new Error('Desktop shell must reference the local stylesheet and application script.');
}
console.log('Environment OS desktop assets validated.');
