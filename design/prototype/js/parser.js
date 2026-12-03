/* Prototype entry parser (SRS MVP 2 BR-014..BR-022). Throwaway: the real parser is the Go
   package capture/internal/domain/parser. Pure function: parse(text, ctx) → draft. */
(function (root) {
  'use strict';
  const P = root.P;

  // ── Vocabulary ─────────────────────────────────────────────────────
  const UNITS = {
    kg: ['kg', 'kilo', 'kilogram'], g: ['g', 'gr', 'gram'], ons: ['ons'], l: ['l', 'ltr', 'liter'], ml: ['ml'],
    pcs: ['pcs', 'pc', 'bh', 'buah', 'biji'], bungkus: ['bks', 'bungkus', 'pak', 'pack'], butir: ['btr', 'butir'],
    ikat: ['ikat'], sachet: ['sachet', 'saset', 'sct'], botol: ['btl', 'botol'], kaleng: ['klg', 'kaleng'],
    dus: ['dus', 'kardus', 'box'], porsi: ['porsi', 'prs'], gelas: ['gelas', 'cup'], lembar: ['lbr', 'lembar'],
  };
  const UNIT_OF = {};
  Object.entries(UNITS).forEach(([c, xs]) => xs.forEach((x) => (UNIT_OF[x] = c)));
  const QTY_WORDS = { setengah: 500, stengah: 500, seperempat: 250, sepertiga: 333, satu: 1000, dua: 2000, tiga: 3000, empat: 4000, lima: 5000, enam: 6000, tujuh: 7000, delapan: 8000, sembilan: 9000, sepuluh: 10000 };
  const FOOTER = ['total', 'subtotal', 'sub total', 'grand total', 'total belanja', 'tunai', 'cash', 'kembali', 'kembalian', 'ppn', 'dpp', 'pajak', 'non tunai', 'debit', 'kredit', 'qris', 'bayar', 'terima kasih', 'harga jual', 'item', 'qty'];
  const STATED = ['grand total', 'total belanja', 'total'];
  const DISCOUNT = /^(diskon|disc|hemat|potongan|promo|voucher)\b/i;
  const DAYS = ['minggu', 'senin', 'selasa', 'rabu', 'kamis', 'jumat', 'sabtu'];
  const MONTHS = ['jan', 'feb', 'mar', 'apr', 'mei', 'jun', 'jul', 'agu', 'sep', 'okt', 'nov', 'des'];
  const HEADERS = {
    name: ['nama', 'barang', 'item', 'produk', 'nama barang', 'keterangan barang', 'description'],
    quantity: ['qty', 'jumlah', 'jml', 'kuantitas', 'banyak', 'quantity'],
    unit: ['satuan', 'unit', 'sat'],
    unit_price: ['harga', 'harga satuan', 'harga/unit', 'price', '@'],
    line_total: ['total', 'subtotal', 'jumlah harga', 'total harga', 'amount', 'nilai'],
    category: ['kategori', 'category'], date: ['tanggal', 'tgl', 'date'],
    description: ['keterangan', 'catatan', 'note', 'notes'], store: ['toko', 'store', 'merchant'],
    receipt: ['nota', 'no nota', 'no. nota', 'struk', 'invoice'],
  };
  const LUMBUNG = ['name', 'quantity', 'unit', 'unit_price', 'line_total', 'category', 'date'];

  // ── Tokens (BR-014, BR-015) ────────────────────────────────────────
  /** Amount token → integer IDR, or null. Bare numbers < 1000 return {bare}. */
  function amountOf(tok) {
    const s = tok.toLowerCase().replace(/^rp\.?/, '');
    const neg = s.startsWith('-');
    const body = neg ? s.slice(1) : s;
    if (/^\d+(?:[.,]\d+)?(k|rb|ribu|jt|juta)$/.test(body) || /^\d{1,3}([.,]\d{3})+$/.test(body) || /^\d{4,}$/.test(body) || (/^\d+$/.test(body) && /^rp/i.test(tok))) {
      const v = P.parseIDR(body); return v === null ? null : { value: neg ? -v : v };
    }
    if (/^\d{1,3}$/.test(body)) return { bare: Number(body) };
    return null;
  }
  function qtyOf(tok) {
    const t = tok.toLowerCase();
    if (t in QTY_WORDS) return QTY_WORDS[t];
    let m = t.match(/^(\d+)\/(\d+)$/); if (m && Number(m[2])) return Math.round((Number(m[1]) * 1000) / Number(m[2]));
    if (/^\d+(?:[.,]\d{1,3})?$/.test(t)) return P.parseQty(t);
    return null;
  }
  const unitOf = (tok) => UNIT_OF[tok.toLowerCase()] || null;
  const letters = (s) => /[a-zA-ZÀ-ÿ]/.test(s);

  // ── Dates (BR-018) ─────────────────────────────────────────────────
  function lastDow(ref, dow) { let d = ref; for (let i = 0; i < 7; i++) { if (new Date(d + 'T00:00:00Z').getUTCDay() === dow) return d; d = P.addDays(d, -1); } return ref; }
  function lastDom(ref, day) {
    let p = ref.slice(0, 7);
    for (let i = 0; i < 13; i++) { const last = Number(P.periodLast(p).slice(8)); if (day <= last) { const d = p + '-' + String(day).padStart(2, '0'); if (d <= ref) return d; } p = P.addPeriod(p, -1); }
    return null;
  }
  const iso = (y, m, d) => `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
  /** Finds date expressions in a lower-case string; returns [{date, text}] and the string without them. */
  function takeDates(s, ref) {
    const found = [];
    const take = (re, fn) => { s = s.replace(re, (...m) => { const d = fn(m); if (d !== undefined) { found.push(d); return ' '; } return m[0]; }); };
    take(/\bkemarin lusa\b/g, () => P.addDays(ref, -2));
    take(/\b(kemarin|kmrn|kmarin)\b/g, () => P.addDays(ref, -1));
    take(/\b(hari ini|tadi|td|barusan)\b/g, () => ref);
    take(/\b(besok|lusa)\b/g, (m) => P.addDays(ref, m[1] === 'besok' ? 1 : 2));
    take(/\b(\d{4})-(\d{2})-(\d{2})\b/g, (m) => iso(m[1], m[2], m[3]));
    take(new RegExp('\\b(\\d{1,2})[/-](\\d{1,2})(?:[/-](\\d{2,4}))?\\b(?!\\s*(?:' + Object.keys(UNIT_OF).join('|') + ')\\b)', 'g'), (m) => {
      if (m[3]) { const y = m[3].length === 2 ? 2000 + Number(m[3]) : Number(m[3]); return iso(y, m[2], m[1]); }
      const y = Number(ref.slice(0, 4)); const d = iso(y, m[2], m[1]); return d <= ref ? d : iso(y - 1, m[2], m[1]);
    });
    take(/\b(?:tgl|tanggal)\.?\s*(\d{1,2})\b/g, (m) => lastDom(ref, Number(m[1])) || undefined);
    take(new RegExp('\\b(\\d{1,2})\\s+(' + MONTHS.join('|') + ')[a-z]*(?:\\s+(\\d{4}))?\\b', 'g'), (m) => {
      const mo = MONTHS.indexOf(m[2]) + 1; const y = m[3] ? Number(m[3]) : Number(ref.slice(0, 4));
      const d = iso(y, mo, m[1]); return m[3] || d <= ref ? d : iso(y - 1, mo, m[1]);
    });
    take(new RegExp('\\b(' + DAYS.join('|') + ')\\b', 'g'), (m) => lastDow(ref, DAYS.indexOf(m[1])));
    return { dates: found, rest: s };
  }

  // ── One item part of free text (BR-015..BR-017) ────────────────────
  function parsePart(raw, ref) {
    let text = raw, note = null;
    const nm = text.match(/\s--\s*(.+)$/) || text.match(/\(([^)]*)\)\s*$/);
    if (nm) { note = nm[1].trim(); text = text.slice(0, nm.index); }
    let tag = null;
    text = text.replace(/#(\S+)/, (_, t) => { tag = t; return ' '; }).replace(/\bkategori\s+(.+)$/i, (_, t) => { tag = t; return ' '; });
    const dt = takeDates(text.toLowerCase(), ref);
    // keep original case for the name: rebuild from the lower-case result positions
    const kept = dt.rest.split(/\s+/).filter(Boolean);
    let orig = text.split(/\s+/).filter(Boolean);
    if (dt.dates.length) orig = orig.filter((w) => kept.includes(w.toLowerCase()));
    // normalize tokens: split "2kg", join "24 ribu", "rp 24.000", "@ 28k"
    const toks = [];
    for (let i = 0; i < orig.length; i++) {
      let w = orig[i]; const lw = w.toLowerCase(), nx = (orig[i + 1] || '').toLowerCase();
      if (/^(rp\.?)$/.test(lw) && /^[\d.,]+/.test(nx)) { w = w + orig[++i]; }
      else if (/^\d+(?:[.,]\d+)?$/.test(lw) && /^(k|rb|ribu|jt|juta)$/.test(nx)) { w = w + orig[++i]; }
      const m = w.match(/^(\d+(?:[.,]\d+)?)([a-zA-Z]+)$/);
      if (m && unitOf(m[2])) { toks.push(m[1], m[2]); continue; }
      const x = w.match(/^(\d+)x$/i) || w.match(/^x(\d+)$/i);
      if (x) { toks.push(x[1], 'x'); continue; }
      if (w.startsWith('@') && w.length > 1) { toks.push('@', w.slice(1)); continue; }
      toks.push(w);
    }
    const it = { name: [], qty: null, unit: null, unitPrice: null, amounts: [], bare: [], note, tag, dates: dt.dates, receipt: false };
    // receipt layout: trailing "q p t" with round(q×p) = t (BR-016 rule 2)
    if (toks.length >= 4) {
      const [q, p, t] = toks.slice(-3); const qm = qtyOf(q), pa = amountOf(p), ta = amountOf(t);
      const pv = pa && (pa.value ?? pa.bare), tv = ta && (ta.value ?? ta.bare);
      if (qm && pv != null && tv != null && Math.floor((qm * pv + 500) / 1000) === tv && letters(toks.slice(0, -3).join(' '))) {
        it.qty = qm; it.unitPrice = pv; it.receipt = true; toks.splice(-3);
      }
    }
    for (let i = 0; i < toks.length; i++) {
      const w = toks[i], lw = w.toLowerCase(), nx = toks[i + 1];
      if (lw === '@' || lw === 'per') { const a = nx && amountOf(nx); if (a && a.value != null) { it.unitPrice = a.value; i++; continue; } }
      if (lw === 'x') { const a = nx && amountOf(nx); if (a) { it.unitPrice = a.value ?? a.bare; i++; if (it.qty == null) it.qty = 1000; continue; } continue; }
      if (lw === 'selusin' || /^\d+$/.test(lw) && (nx || '').toLowerCase() === 'lusin') { it.qty = 12000 * (lw === 'selusin' ? 1 : Number(lw)); it.unit = it.unit || 'pcs'; if (lw !== 'selusin') i++; continue; }
      const se = lw.match(/^se(kilo|ons|bungkus|botol|ikat|porsi|gelas|liter)$/);
      if (se) { it.qty = 1000; it.unit = unitOf(se[1]); continue; }
      const q = qtyOf(lw), u = nx && unitOf(nx);
      if (q != null && u && !amountOf(w)?.value) { it.qty = q; it.unit = u; i++; continue; }
      if (q != null && (nx || '').toLowerCase() === 'x') { it.qty = q; continue; }
      if (lw in QTY_WORDS) { it.qty = q; continue; }
      if (/^\d+\/\d+$/.test(lw)) { it.qty = q; continue; }
      const a = amountOf(w);
      if (a && a.value != null) { it.amounts.push(a.value); continue; }
      if (a && a.bare != null) { it.bare.push(a.bare); continue; }
      if (unitOf(lw) && it.qty != null && !it.unit) { it.unit = unitOf(lw); continue; }
      it.name.push(w);
    }
    it.name = it.name.join(' ').trim();
    if (!letters(it.name)) it.name = '';
    return it;
  }

  // ── Category (BR-019) ──────────────────────────────────────────────
  const norm = (s) => s.toLowerCase().replace(/[\s&]+/g, '');
  function resolveTag(tag, cats) {
    const active = cats.filter((c) => !c.archived), t = norm(tag);
    const exact = active.filter((c) => norm(c.name) === t);
    if (exact.length === 1) return { id: exact[0].id };
    const pre = active.filter((c) => norm(c.name).startsWith(t));
    if (pre.length === 1) return { id: pre[0].id };
    return { choices: (pre.length ? pre : active.filter((c) => norm(c.name).includes(t.slice(0, 3)))).map((c) => c.id) };
  }

  // ── Tables (BR-022) ────────────────────────────────────────────────
  function detectTable(lines) {
    for (const sep of ['|', '\t', ';']) {
      const n = lines.filter((l) => l.split(sep).length - 1 >= 2).length;
      if (n >= 2) return sep;
    }
    return null;
  }
  function cellsOf(line, sep) {
    let c = line.split(sep).map((x) => x.trim());
    if (sep === '|') { if (c[0] === '') c.shift(); if (c[c.length - 1] === '') c.pop(); }
    return c;
  }
  const headerKey = (cell) => { const h = cell.toLowerCase().replace(/[^a-z/@ .]/g, '').trim(); return Object.keys(HEADERS).find((k) => HEADERS[k].includes(h)) || null; };

  // ── Main ───────────────────────────────────────────────────────────
  /**
   * ctx: { today, history: {lowerName: {category, unit}}, lastCategory, categories }
   * returns { items, categoryId, categoryNote, date, description, statedTotal, total, issues, warnings, mapping, kind }
   */
  function parse(text, ctx) {
    const ref = ctx.today;
    const lines = String(text || '').split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
    const items = [], issues = [], warnings = [], dates = [];
    let statedTotal = null, description = null, tag = null, mapping = null, kind = 'text';
    const addIssue = (code, item, field, extra) => issues.push(Object.assign({ code, item, field }, extra || {}));
    const pushItem = (o) => { items.push(Object.assign({ notes: [] }, o)); return items.length - 1; };
    const discount = (amount) => {
      const k = items.length - 1;
      if (k < 0) { addIssue('ambiguous_discount', null, 'price', { amount }); return; }
      const it = items[k], sub = it.basis === 'unit' ? Math.floor((it.qtyMilli * it.price + 500) / 1000) : it.price;
      if (amount > sub) { addIssue('ambiguous_discount', k, 'price', { amount }); return; }
      it.basis = 'total'; it.price = sub - amount; it.notes.push('diskon ' + P.formatIDR(amount));
    };
    const footer = (line) => {
      const l = line.toLowerCase().replace(/[:|]/g, ' ').replace(/\s+/g, ' ').trim();
      const w = FOOTER.find((f) => l === f || l.startsWith(f + ' '));
      if (!w) return false;
      if (STATED.includes(w) && statedTotal === null) { const a = l.split(' ').map(amountOf).find((x) => x && x.value != null); if (a) statedTotal = a.value; }
      return true;
    };

    const sep = detectTable(lines);
    if (sep) {
      kind = 'table';
      let rows = lines.filter((l) => !/^[\s|:\-]+$/.test(l)).map((l) => cellsOf(l, sep));
      const hi = rows.findIndex((r) => r.filter(headerKey).length >= 2);
      if (hi >= 0) { mapping = rows[hi].map(headerKey); rows = rows.slice(hi + 1); }
      else {
        const lum = rows.filter((r) => r.length >= 5 && r.length <= 7 && qtyOf(r[1]) && amountOf(r[3]) && amountOf(r[4]));
        if (lum.length && lum.length === rows.filter((r) => !footer(r.join(' ')) && !DISCOUNT.test(r[0])).length) { mapping = LUMBUNG.slice(); kind = 'lumbung'; }
        else {
          const sample = rows.find((r) => r.length >= 2) || [];
          let money = 0;
          mapping = sample.map((c) => { if (letters(c) && !unitOf(c)) return 'name'; if (unitOf(c)) return 'unit'; const q = qtyOf(c); if (q != null && q <= 1000000 && !amountOf(c)?.value) return 'quantity'; money++; return 'money'; });
          let m = 0; const vals = sample.map((c, i) => (mapping[i] === 'money' ? (amountOf(c)?.value ?? 0) : -1));
          const maxI = vals.indexOf(Math.max(...vals));
          mapping = mapping.map((k, i) => (k === 'money' ? (money > 1 && i === maxI ? 'line_total' : (m++, money > 1 ? 'unit_price' : 'line_total')) : k));
          addIssue('columns_guessed', null, 'columns', { mapping });
        }
      }
      rows.forEach((r) => {
        const line = r.join(' ');
        if (DISCOUNT.test(r[0] || '')) { const a = r.map(amountOf).filter((x) => x && x.value != null).pop(); if (a) discount(Math.abs(a.value)); return; }
        if (footer(line)) return;
        const get = (k) => { const i = mapping.indexOf(k); return i >= 0 ? (r[i] || '').trim() : ''; };
        const name = get('name'); if (!name && !r.some((c) => c)) return;
        const q = get('quantity') ? qtyOf(get('quantity')) : 1000;
        const up = get('unit_price') ? amountOf(get('unit_price')) : null, lt = get('line_total') ? amountOf(get('line_total')) : null;
        const basis = lt && lt.value != null ? 'total' : 'unit';
        const price = basis === 'total' ? lt.value : up && up.value != null ? up.value : null;
        const k = pushItem({ name, qtyMilli: q || 1000, unit: unitOf(get('unit')) || get('unit') || 'pcs', basis, price });
        if (!name) addIssue('missing_name', k, 'name');
        if (price === null) addIssue('missing_amount', k, 'price');
        if (get('category') && !tag) tag = get('category');
        if (get('date')) dates.push(...takeDates(get('date').toLowerCase(), ref).dates);
      });
    } else {
      const parts = [];
      lines.forEach((line, li) => {
        if (DISCOUNT.test(line) || /^-\s?\d/.test(line)) { parts.push({ discount: line }); return; }
        if (footer(line)) return;
        const d = takeDates(line.toLowerCase(), ref);
        if (d.dates.length && !d.rest.trim()) { dates.push(...d.dates); return; }
        line.split(/;|,(?=\s|[a-zA-Z])/).map((x) => x.trim()).filter(Boolean).forEach((x) => parts.push({ text: x, li }));
      });
      const parsed = parts.map((p) => (p.text ? Object.assign(parsePart(p.text, ref), { li: p.li, text: p.text }) : p));
      const hasItems = parsed.some((p) => p.name && (p.amounts?.length || p.unitPrice != null));
      parsed.forEach((p, idx) => {
        if (p.discount) { const a = p.discount.split(/\s+/).map(amountOf).filter((x) => x && x.value != null).pop(); if (a) discount(Math.abs(a.value)); return; }
        dates.push(...p.dates); if (p.tag) tag = p.tag;
        const hasAmount = p.amounts.length || p.unitPrice != null;
        if (idx === 0 && p.li === 0 && p.name && !hasAmount && !p.bare.length && hasItems && lines.length > 1) { description = p.name; return; }
        if (!p.name && !hasAmount && !p.bare.length && p.qty == null) { if (!letters(p.text) && !/\d/.test(p.text)) addIssue('unparsed_line', null, 'line', { text: p.text }); return; }
        let basis = 'total', price = null;
        if (p.unitPrice != null) { basis = 'unit'; price = p.unitPrice; }
        else if (p.amounts.length === 1) price = p.amounts[0];
        const hist = ctx.history[(p.name || '').toLowerCase()];
        const unit = p.unit || (hist && hist.unit) || 'pcs';
        const k = pushItem({ name: p.name, qtyMilli: p.qty ?? 1000, unit, basis, price, note: p.note });
        if (p.note) description = description ? description + '; ' + p.note : p.note;
        if (!p.name) addIssue('missing_name', k, 'name');
        else if (price === null && p.amounts.length > 1) addIssue('ambiguous_amount', k, 'price', { choices: p.amounts });
        else if (price === null && p.bare.length) { const it = items[k]; it.price = p.bare[0] * 1000; it.notes.push('dibaca ' + P.formatIDR(it.price)); } // D2-13
        else if (price === null) addIssue('missing_amount', k, 'price');
        if (p.qty != null && p.qty % 1000 !== 0 && !p.unit && !(hist && hist.unit)) addIssue('ambiguous_unit', k, 'unit', { choices: ['kg', 'g', 'pcs'] });
      });
    }

    // date
    const uniq = [...new Set(dates)];
    let date = uniq[0] || ref;
    if (uniq.length > 1) addIssue('ambiguous_date', null, 'date', { choices: uniq });
    else if (date > ref) addIssue('future_date', null, 'date', { value: date });
    else if (date < '2000-01-01') addIssue('out_of_range', null, 'date');

    // category
    let categoryId = null, categoryNote = null;
    if (tag) { const r = resolveTag(tag, ctx.categories); if (r.id) categoryId = r.id; else addIssue('unknown_category', null, 'category', { choices: r.choices, text: tag }); }
    if (!categoryId && !tag) {
      const score = {};
      items.forEach((it) => { const h = ctx.history[(it.name || '').toLowerCase()]; if (h && h.category) { const s = (score[h.category] = score[h.category] || { n: 0, sub: 0 }); s.n++; s.sub += it.price || 0; } });
      const best = Object.entries(score).sort((a, b) => b[1].n - a[1].n || b[1].sub - a[1].sub)[0];
      if (best) { categoryId = best[0]; categoryNote = 'kategori dari riwayat'; }
      else if (ctx.lastCategory) { categoryId = ctx.lastCategory; categoryNote = 'kategori terakhir dipakai'; }
      else addIssue('missing_category', null, 'category');
    }

    // amounts (BR-002) and totals
    items.forEach((it) => {
      if (it.price != null && it.qtyMilli) Object.assign(it, P.computeItem(it.qtyMilli, it.basis, it.price));
      else { it.unitPrice = null; it.subtotal = 0; }
    });
    const total = items.reduce((a, it) => a + (it.subtotal || 0), 0);
    if (statedTotal !== null && statedTotal !== total) warnings.push({ code: 'total_mismatch', stated: statedTotal, total, diff: statedTotal - total });
    if (items.length > 100) addIssue('too_many_items', null, 'items');
    return { kind, items, categoryId, categoryNote, date, description, statedTotal, total, issues, warnings, mapping };
  }

  P.parser = { parse, UNITS };
  if (typeof module !== 'undefined') module.exports = P.parser;
})(typeof window !== 'undefined' ? window : globalThis);
