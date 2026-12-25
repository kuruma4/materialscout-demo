import { readFile, writeFile } from 'node:fs/promises';

const path = new URL('../dist/index.html', import.meta.url);
let html = await readFile(path, 'utf8');
html = html.replace(/<script type="module" crossorigin src="\.\/assets\/index\.js"><\/script>/, '<script defer src="./assets/index.js"></script>');
await writeFile(path, html, 'utf8');
console.log('Offline build prepared: dist/index.html uses a classic script');
