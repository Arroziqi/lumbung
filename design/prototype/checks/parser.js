/* Prototype parser checks: node design/prototype/checks/parser.js
   1. Parser vectors PV-001..PV-031 (SRS MVP 2 Appendix B) must all pass.
   2. Accuracy on contracts/fixtures/entry-corpus.jsonl is reported (target ≥ 90%, PRD MVP 2 §6).
   PV-032..PV-039 (SRS MVP 2 1.1.0) are implemented by the Go parser in M7.1, not here. */
const path = require('path');
const fs = require('fs');
const root = path.join(__dirname, '..', '..', '..');
globalThis.P = require(path.join(root, 'design/prototype/js/lib.js'));
require(path.join(root, 'design/prototype/js/parser.js'));
const cats = [['makan-minum', 'Makan & Minum'], ['belanja-dapur', 'Belanja Dapur'], ['transportasi', 'Transportasi'], ['kebutuhan-rumah', 'Kebutuhan Rumah'], ['tagihan-utilitas', 'Tagihan & Utilitas'], ['kesehatan', 'Kesehatan'], ['hiburan', 'Hiburan'], ['belanja', 'Belanja'], ['lainnya', 'Lainnya']].map(([id, name]) => ({ id, name }));
const ctx = { today: '2026-12-02', history: { beras: { category: 'belanja-dapur', unit: 'kg' }, teh: { category: 'makan-minum' } }, lastCategory: 'lainnya', categories: cats };
const has = (d, code) => d.issues.some((i) => i.code === code);
const V = [
  ['PV-001', 'teh 10k', (d) => d.items[0].subtotal === 10000 && d.categoryId === 'makan-minum' && d.date === '2026-12-02' && !d.issues.length],
  ['PV-002', 'ayam setengah kilo 24k', (d) => d.items[0].qtyMilli === 500 && d.items[0].unit === 'kg' && d.items[0].subtotal === 24000 && d.items[0].unitPrice === 48000 && d.categoryId === 'lainnya'],
  ['PV-003', 'telur 2kg @28k', (d) => d.items[0].basis === 'unit' && d.items[0].subtotal === 56000 && d.items[0].qtyMilli === 2000],
  ['PV-004', 'telur 2kg 56k', (d) => d.items[0].basis === 'total' && d.items[0].subtotal === 56000],
  ['PV-005', 'teh 10k, gula 15k', (d) => d.items.length === 2 && d.total === 25000 && d.categoryId === 'makan-minum'],
  ['PV-006', 'servis motor 1,5jt', (d) => d.items[0].name === 'servis motor' && d.total === 1500000],
  ['PV-007', 'indomie 3 x 3.500', (d) => d.items[0].name === 'indomie' && d.items[0].qtyMilli === 3000 && d.items[0].basis === 'unit' && d.total === 10500],
  ['PV-008', 'beras 5 kg 72.500 kemarin', (d) => d.total === 72500 && d.categoryId === 'belanja-dapur' && d.date === '2026-12-01' && d.items[0].unit === 'kg'],
  ['PV-009', 'sayur 12rb tgl 30', (d) => d.total === 12000 && d.date === '2026-11-30'],
  ['PV-010', 'bakso 25k senin', (d) => d.total === 25000 && d.date === '2026-11-30'],
  ['PV-011', 'kopi 18k #makan', (d) => d.categoryId === 'makan-minum' && d.total === 18000],
  ['PV-012', 'kopi 18k #b', (d) => d.issues.some((i) => i.code === 'unknown_category' && i.choices.join() === 'belanja-dapur,belanja')],
  ['PV-013', 'teh 10', (d) => d.items[0].subtotal === 10000 && !d.issues.length && d.items[0].notes.some((n) => n.startsWith('dibaca'))],
  ['PV-014', 'gula', (d) => has(d, 'missing_amount')],
  ['PV-015', 'martabak 35k besok', (d) => has(d, 'future_date')],
  ['PV-016', 'selusin telur 30k', (d) => d.items[0].name === 'telur' && d.items[0].qtyMilli === 12000 && d.total === 30000],
  ['PV-017', 'bawang seperempat 10k', (d) => has(d, 'ambiguous_unit')],
  ['PV-018', '1/2 kg daging 70k', (d) => d.items[0].name === 'daging' && d.items[0].qtyMilli === 500 && d.items[0].unit === 'kg' && d.total === 70000],
  ['PV-019', 'Rp24.000 ayam', (d) => d.items[0].name === 'ayam' && d.total === 24000],
  ['PV-020', 'parkir 2k (motor)', (d) => d.total === 2000 && d.description === 'motor' && d.items[0].name === 'parkir'],
  ['PV-021', 'teh 10k\ngula 15k\nkemarin', (d) => d.items.length === 2 && d.total === 25000 && d.date === '2026-12-01'],
  ['PV-022', 'teh 10k kemarin\ngula 15k tgl 30', (d) => has(d, 'ambiguous_date')],
  ['PV-023', 'TEH PUCUK 2 3.500 7.000', (d) => d.items[0].name === 'TEH PUCUK' && d.items[0].qtyMilli === 2000 && d.items[0].basis === 'unit' && d.total === 7000],
  ['PV-024', 'INDOMARET CIPUTAT\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 17.000\nTUNAI 20.000\nKEMBALI 3.000', (d) => d.items.length === 2 && d.items[1].subtotal === 10000 && d.total === 17000 && !d.warnings.length && d.description === 'INDOMARET CIPUTAT'],
  ['PV-025', 'INDOMARET CIPUTAT\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 19.000\nTUNAI 20.000\nKEMBALI 3.000', (d) => d.warnings.some((w) => w.code === 'total_mismatch' && w.diff === 2000)],
  ['PV-026', '| Nama | Qty | Satuan | Harga | Total |\n|---|---|---|---|---|\n| Telur | 2 | kg | 28.000 | 56.000 |\n| Minyak | 1 | l | 18.500 | 18.500 |', (d) => d.items.length === 2 && d.total === 74500 && !d.issues.length],
  ['PV-027', 'Beras\t5\tkg\t14500\t72500\nGula\t1\tkg\t15000\t15000', (d) => d.items[0].subtotal === 72500 && d.categoryId === 'belanja-dapur' && !d.issues.length],
  ['PV-028', 'Gula;1;kg;15000\nKopi;2;bungkus;5000', (d) => d.items.length === 2 && has(d, 'columns_guessed')],
  ['PV-029', 'teh 10k; 2 x', (d) => has(d, 'missing_name')],
  ['PV-030', 'beli sabun\n???', (d) => has(d, 'missing_amount') && has(d, 'unparsed_line')],
  ['PV-031', 'sayur 12rb 30/11', (d) => d.total === 12000 && d.date === '2026-11-30'],
];
let bad = 0;
for (const [id, text, ok] of V) { let d; try { d = P.parser.parse(text, ctx); } catch (e) { d = null; } if (!d || !ok(d)) { bad++; console.log('FAIL', id); } }
console.log(`parser vectors: ${V.length - bad}/${V.length}`);

const cases = fs.readFileSync(path.join(root, 'contracts/fixtures/entry-corpus.jsonl'), 'utf8').trim().split('\n').map(JSON.parse);
let pass = 0; const fails = [];
for (const c of cases) {
  const d = P.parser.parse(c.text, { today: c.ref, history: {}, lastCategory: 'lainnya', categories: cats });
  const norm = (i) => ({ name: i.name.toLowerCase(), qty: String(Number(i.qty)), unit: i.unit, basis: i.basis, price: i.price });
  const got = d.items.map((i) => norm({ ...i, qty: i.qtyMilli / 1000 })), exp = c.expect.items.map(norm);
  const why = [];
  if (JSON.stringify(got) !== JSON.stringify(exp)) why.push('items');
  if ((c.expect.date || c.ref) !== d.date) why.push('date');
  if ('description' in c.expect && (c.expect.description || null) !== (d.description || null)) why.push('description');
  if ('stated_total' in c.expect && c.expect.stated_total !== d.statedTotal) why.push('stated_total');
  if ((c.expect.issues || []).slice().sort().join() !== d.issues.map((i) => i.code).sort().join()) why.push('issues');
  if (why.length) fails.push(`${c.id} ${why.join(',')}`); else pass++;
}
console.log(`corpus accuracy: ${pass}/${cases.length} = ${((100 * pass) / cases.length).toFixed(1)}%`);
if (process.argv.includes('-v')) fails.forEach((f) => console.log('  ' + f));
process.exitCode = bad ? 1 : 0;
