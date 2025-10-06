// benchmark.mjs (versão corrigida)
import { readdir, readFile } from 'node:fs/promises';
import path from 'node:path';

const dataDir = './sample_data';

function buildXML(parts) {
  // Usar array.join('') é a forma mais eficiente de construir strings em JS
  const xmlParts = [
    '<?xml version="1.0" encoding="UTF-8"?><cte>',
    `<id>${parts[0]}</id>`,
    `<remetente>${parts[1]}</remetente>`,
    `<destinatario>${parts[2]}</destinatario>`,
    `<origem>${parts[3]}</origem>`,
    `<destino>${parts[4]}</destino>`,
    `<valor>${parts[5]}</valor>`,
    `<obs>${parts[6]}</obs>`,
    '</cte>',
  ];
  return xmlParts.join('');
}

async function main() {
  const files = await readdir(dataDir);
  const start = performance.now();

  for (const file of files) {
    const filePath = path.join(dataDir, file);
    const content = await readFile(filePath, 'utf-8');

    // A operação principal que estamos medindo!
    const parts = content.split(',');
    buildXML(parts); // O resultado é descartado para focar no custo da operação
  }

  const end = performance.now();
  const duration = (end - start) / 1000; // em segundos

  console.log(`Node.js/Bun/Deno processou e construiu XML para ${files.length} arquivos em ${duration.toFixed(2)}s`);
}

main();