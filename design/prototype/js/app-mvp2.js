/* MVP 2 interactions: S-06 text mode, S-16 Telegram, S-19 Impor, S-20 bot. Loaded after app.js. */
(function () {
  'use strict';
  const P = window.P, st = P.st;
  const frame = document.getElementById('frame');
  const rp = P.formatIDR, esc = P.esc;
  const rerender = () => window.dispatchEvent(new Event('p:render'));
  const toast = (msg) => { st.toast = { msg }; rerender(); setTimeout(() => { if (st.toast && st.toast.msg === msg) { st.toast = null; rerender(); } }, 4000); };

  // MVP 2 state is initialized in screens-mvp2.js (it must exist before app.js renders).

  // ── Parser context: history snapshot (SRS-PRS-009) ─────────────────
  function ctx() {
    const history = {};
    P.itemSuggestions('', 500).forEach((s) => { history[s.name.toLowerCase()] = { category: s.category }; });
    const mine = [...P.txs()].filter((t) => t.createdBy === P.meId()).sort((a, b) => b.createdAt.localeCompare(a.createdAt))[0];
    return { today: P.today(), history, lastCategory: (mine && mine.categoryId) || null, categories: st.data.categories };
  }
  function duplicateOf(d) {
    const names = d.items.map((i) => i.name.toLowerCase()).sort().join('|');
    return P.txs().find((t) => t.date === d.date && t.total === d.total && t.items.map((i) => i.name.toLowerCase()).sort().join('|') === names);
  }
  /** Draft → S-06 item blocks; issue item indexes stay aligned (one block per draft item). */
  function draftToSheet(sh, d) {
    sh.items = d.items.length ? d.items.map((it) => {
      const pc = it.unitPrice != null ? P.priceChange(it, d.date, new Date().toISOString()) : null;
      return { name: it.name, qty: P.formatQty(it.qtyMilli), unit: it.unit, basis: it.basis,
        price: it.price == null ? '' : String(it.price), open: it.qtyMilli !== 1000 || it.basis === 'unit' || it.unit !== 'pcs',
        notes: it.notes.concat(pc ? [P.mvp2.changeText(pc)] : []), priceChange: pc };
    }) : [{ name: '', price: '', qty: '1', unit: 'pcs', basis: 'total', open: false }];
    sh.date = d.date; if (d.categoryId) sh.category = d.categoryId;
    sh.categoryNote = d.categoryNote; sh.description = d.description || ''; sh.showMore = !!d.description;
    sh.issues = d.issues.slice(); sh.warnings = d.warnings.slice();
    const dup = d.issues.length ? null : duplicateOf(d);
    if (dup) sh.warnings.push({ code: 'possible_duplicate', title: P.txTitle(dup), total: dup.total, date: dup.date });
    sh.draft = true; sh.mode = 'form';
  }

  // ── S-19 import model ──────────────────────────────────────────────
  const SAMPLE = 'Tanggal\tToko\tBarang\tQty\tSatuan\tHarga\tTotal\n20/11/2026\tPasar Ciputat\tAyam\t1\tkg\t38000\t38000\n20/11/2026\tPasar Ciputat\tCabai\t0,25\tkg\t60000\t15000\n20/11/2026\tPasar Ciputat\tTomat\t1\tkg\t12000\t12000\n21/11/2026\tIndomaret\tTeh Pucuk\t2\tbotol\t3500\t7000\n21/11/2026\tIndomaret\tRoti\t1\tpcs\t12000\t12000\n22/11/2026\t\tParkir\t1\t\t\t2000\n22/11/2026\t\tGula\t1\tkg\t\t\n27/11/2026\t\tBensin\t1\t\t\t20000';
  const HDR = { name: ['nama', 'barang', 'item', 'produk', 'nama barang'], quantity: ['qty', 'jumlah', 'jml', 'kuantitas'], unit: ['satuan', 'unit'], unit_price: ['harga', 'harga satuan', 'price'], line_total: ['total', 'subtotal', 'jumlah harga'], category: ['kategori'], date: ['tanggal', 'tgl', 'date'], description: ['keterangan', 'catatan'], store: ['toko', 'store'], receipt: ['nota', 'no nota', 'struk'] };
  const hkey = (c) => Object.keys(HDR).find((k) => HDR[k].includes(c.toLowerCase().trim())) || 'skip';
  function splitRows(text) {
    const lines = text.split(/\r?\n/).filter((l) => l.trim());
    const sep = ['\t', ';', ',', '|'].find((s) => lines.slice(0, 20).every((l) => l.includes(s))) || '\t';
    return lines.map((l) => l.split(sep).map((c) => c.trim().replace(/^"(.*)"$/, '$1')));
  }
  function loadImport() {
    const im = st.imp; im.err = null;
    if (!im.text.trim()) { im.err = 'Pilih file atau tempel data dulu.'; return false; }
    const rows = splitRows(im.text);
    if (rows.length > 1001) { im.err = 'Lebih dari 1.000 baris. Pecah file menjadi beberapa bagian.'; return false; }
    const header = rows[0].filter((c) => hkey(c) !== 'skip').length >= 2;
    const data = header ? rows.slice(1) : rows;
    im.cols = rows[0].map((c, i) => ({ header: header ? c : null, samples: data.slice(0, 3).map((r) => r[i] || '—') }));
    im.mapping = header ? rows[0].map(hkey) : rows[0].map((_, i) => ['name', 'quantity', 'unit', 'unit_price', 'line_total'][i] || 'skip');
    im.rows = data; im.skips = {}; im.merges = {};
    const hash = im.text.trim();
    im.dupe = im.imported[hash] || null;
    return true;
  }
  function amount(s) { return s ? P.parseIDR(s) : null; }
  function parseDate(s) {
    const m = (s || '').match(/^(\d{1,2})[/-](\d{1,2})[/-](\d{4})$/); if (m) return `${m[3]}-${m[2].padStart(2, '0')}-${m[1].padStart(2, '0')}`;
    if (/^\d{4}-\d{2}-\d{2}$/.test(s || '')) return s; return null;
  }
  /** BR-022 rows + BR-023 grouping; merges keyed by group key. */
  P.importPreview = function () {
    const im = st.imp, c = ctx();
    const col = (r, k) => { const i = im.mapping.indexOf(k); return i >= 0 ? (r[i] || '').trim() : ''; };
    const rows = im.rows.map((r, idx) => {
      const name = col(r, 'name'), q = P.parseQty(col(r, 'quantity') || '1') || 1000;
      const lt = amount(col(r, 'line_total')), up = amount(col(r, 'unit_price'));
      const basis = lt != null ? 'total' : 'unit', price = lt != null ? lt : up;
      const date = parseDate(col(r, 'date')) || im.defaultDate;
      const issues = [];
      if (!name) issues.push('Nama barang belum ada');
      if (price == null) issues.push('Harga belum ada');
      if (date > P.today()) issues.push('Tanggal di masa depan');
      const sub = price != null ? P.computeItem(q, basis, price).subtotal : null;
      return { idx, name, qtyMilli: q, unit: col(r, 'unit') || 'pcs', basis, price, subtotal: sub, date, store: col(r, 'store') || col(r, 'receipt'), issues, skip: !!im.skips[idx] };
    });
    const groups = [];
    rows.forEach((r) => {
      const key = r.store ? r.date + '|' + r.store : r.date + '|#' + r.idx;
      let g = groups.find((x) => x.key === key);
      if (!g) groups.push((g = { key, date: r.date, store: r.store, rows: [] }));
      g.rows.push(r);
    });
    // merges: a group merged into the one above it (same date)
    for (let i = groups.length - 1; i > 0; i--) if (im.merges[groups[i].key] && groups[i - 1].date === groups[i].date) { groups[i - 1].rows.push(...groups[i].rows); groups[i - 1].merged = groups[i - 1].merged || []; groups[i - 1].merged.push(groups[i].key); groups.splice(i, 1); }
    groups.forEach((g) => {
      g.total = g.rows.filter((r) => !r.skip).reduce((a, r) => a + (r.subtotal || 0), 0);
      const sc = {}; g.rows.forEach((r) => { const h = c.history[r.name.toLowerCase()]; if (h && h.category) sc[h.category] = (sc[h.category] || 0) + 1; });
      g.category = Object.entries(sc).sort((a, b) => b[1] - a[1])[0]?.[0] || c.lastCategory || 'lainnya';
    });
    return { groups: groups.filter((g) => g.rows.some((r) => !r.skip) || g.rows.length).sort((a, b) => b.date.localeCompare(a.date)) };
  };

  // ── S-20 bot ───────────────────────────────────────────────────────
  let seq = 5000;
  const said = (html, buttons, extra) => st.chat.push(Object.assign({ from: 'bot', html, buttons }, extra || {}));
  function recorded(t, verb) {
    const lines = t.items.map((it) => `${esc(it.name)} ${it.qtyMilli !== 1000 || it.unit !== 'pcs' ? P.formatQty(it.qtyMilli) + ' ' + esc(it.unit) + ' ' : ''}${it.basis === 'unit' && it.qtyMilli !== 1000 ? '× ' + rp(it.unitPrice) + ' = ' : ''}${rp(it.subtotal)}`).join('<br>');
    return `<strong>${verb}</strong> · ${t.items.length > 1 ? t.items.length + ' item · ' : ''}<strong>${rp(t.total)}</strong><br>${lines}<br><span class="xs">${esc(P.cat(t.categoryId).name)} · ${P.fmtDate(t.date)}</span>`;
  }
  function save(d) {
    const items = d.items.map((it, i) => ({ position: i + 1, name: it.name, qtyMilli: it.qtyMilli, unit: it.unit, basis: it.basis, unitPrice: it.unitPrice, subtotal: it.subtotal }));
    const t = { id: 't' + seq++, createdBy: P.meId(), version: 1, createdAt: new Date().toISOString(), date: d.date, categoryId: d.categoryId, description: d.description || null, notes: null, items, total: d.total, source: 'telegram' };
    P.mutate(() => st.data.transactions.push(t), { dates: [t.date] });
    st.lastChatTx = t.id;
    return t;
  }
  function answer(text) {
    const l = text.toLowerCase();
    const d = P.dashboard();
    if (/sisa.*minggu|target minggu/.test(l)) {
      const w = d.currentWeek;
      return w.target == null ? `Minggu ini (${P.fmtRange(w.weekStart, w.weekEnd)}) terpakai ${rp(w.actual)}. Anggaran bulan ini belum diatur.`
        : `<strong>Minggu ini (${P.fmtRange(w.weekStart, w.weekEnd)})</strong><br>Target ${rp(w.target)} · terpakai ${rp(w.actual)}<br><strong>${w.over ? 'Lewat ' + rp(w.actual - w.target) : 'Sisa ' + rp(w.target - w.actual)}</strong> · ${w.over ? 'Di atas target' : 'Sesuai rencana'}`;
    }
    if (/hari ini/.test(l)) return `Hari ini: <strong>${rp(P.actual(P.today(), P.today()))}</strong>`;
    if (/minggu ini/.test(l)) return `Minggu ini: <strong>${rp(d.currentWeek.actual)}</strong>`;
    if (/bulan ini|sisa anggaran/.test(l)) { const m = d.month; return m.budget == null ? `Bulan ini: ${rp(m.actual)}. Anggaran belum diatur.` : `Bulan ini terpakai ${rp(m.actual)} dari ${rp(m.budget)} · <strong>sisa ${rp(m.budget - m.actual)}</strong>`; }
    if (/kategori|boros/.test(l)) return '<strong>Kategori bulan ini</strong><br>' + d.categories.slice(0, 5).map((c) => `${esc(c.category.name)} ${rp(c.amount)}`).join('<br>');
    if (/transaksi terakhir|catatan terakhir/.test(l)) return '<strong>Transaksi terakhir</strong><br>' + d.recent.map((t) => `${P.fmtDate(t.date)} · ${esc(P.txTitle(t))} ${rp(t.total)}`).join('<br>');
    return null;
  }
  function needsFix(d) {
    const lines = d.issues.map((x) => '• ' + (x.code === 'ambiguous_amount' && x.choices.length === 2 ? `${esc(d.items[x.item].name)}: ${rp(x.choices[0])} atau ${rp(x.choices[1])}?` : x.code === 'unknown_category' ? `kategori “${esc(x.text)}” tidak ada` : x.code === 'missing_amount' ? `${esc(d.items[x.item]?.name || 'barang')} belum ada harganya` : x.code === 'future_date' ? 'tanggal di masa depan' : x.code.replace(/_/g, ' '))).join('<br>');
    const x = d.issues[0];
    const buttons = (x.choices || []).map((v) => ({ id: 'fix:' + v, label: x.code === 'unknown_category' ? P.cat(v).name : x.code === 'ambiguous_amount' ? rp(v) : String(v) }));
    buttons.push({ id: 'discard', label: 'Buang' });
    said(`Hampir selesai, ada yang perlu dicek:<br>${lines}<br><span class="xs">Balas dengan perbaikannya, atau pilih di bawah.</span>`, buttons, { draft: d });
  }
  function botSend(text) {
    st.chat.push({ from: 'me', html: esc(text) });
    const l = text.trim().toLowerCase();
    const last = st.data.transactions.find((t) => t.id === st.lastChatTx);
    if (/^(batal|hapus|cancel)$/.test(l)) {
      if (!last) said('Belum ada catatan dari chat untuk dibatalkan.');
      else { P.mutate(() => { st.data.transactions = st.data.transactions.filter((t) => t !== last); }, { dates: [last.date] }); st.lastChatTx = null; said(`<strong>Dibatalkan</strong>: ${esc(P.txTitle(last))} ${rp(last.total)}`); }
      return;
    }
    const corr = l.match(/^harga\s+(\S+)$/);
    if (corr && last) {
      if (last.items.length > 1) { said('Harga barang yang mana? Balas misalnya <code>harga ' + esc(last.items[0].name.toLowerCase()) + ' ' + esc(corr[1]) + '</code>.'); return; }
      const v = P.parseIDR(corr[1]); if (v == null) { said('Harganya belum terbaca. Contoh: <code>harga 12k</code>.'); return; }
      P.mutate(() => { const it = last.items[0]; Object.assign(it, P.computeItem(it.qtyMilli, 'total', v), { basis: 'total' }); last.total = it.subtotal; last.version++; }, { dates: [last.date] });
      said(recorded(last, 'Diubah'), [{ id: 'cancel', label: 'Batalkan' }], { tx: last.id }); return;
    }
    const a = /\d/.test(l) && !/\?$/.test(l) && !/^(sisa|hari ini|minggu ini|bulan ini)/.test(l) ? null : answer(l);
    if (a) { said(a); return; }
    const d = P.parser.parse(text, ctx());
    if (!d.items.length && !d.issues.length) { said('Belum bisa jawab itu. Coba: <code>sisa minggu ini</code>, <code>hari ini habis berapa</code>, <code>teh 10k</code>.'); return; }
    if (d.issues.length) { needsFix(d); return; }
    const t = save(d);
    let html = recorded(t, 'Tercatat');
    if (d.categoryNote === 'kategori terakhir dipakai') html += '<br><span class="xs">Kategori terakhir dipakai — balas <code>kategori …</code> untuk mengubah.</span>';
    d.items.forEach((it) => it.notes.forEach((n) => (html += `<br><span class="xs">${esc(it.name)}: ${esc(n)}</span>`)));
    P.txChanges(t).forEach((c) => (html += `<br><span class="xs">${c.amount > 0 ? '📈' : '📉'} ${esc(c.name)} ${c.amount > 0 ? 'naik' : 'turun'} ${rp(Math.abs(c.amount))} (${rp(c.prev)} → ${rp(c.prev + c.amount)})</span>`));
    said(html, [{ id: 'cancel', label: 'Batalkan' }], { tx: t.id });
  }
  function botButton(k, b) {
    const m = st.chat[k]; if (!m || m.done) return;
    if (b === 'cancel') {
      const t = st.data.transactions.find((x) => x.id === m.tx);
      m.done = true;
      if (!t) { said('Sudah dibatalkan.'); return; }
      P.mutate(() => { st.data.transactions = st.data.transactions.filter((x) => x !== t); }, { dates: [t.date] });
      m.html = `<strong>Dibatalkan</strong>: ${esc(P.txTitle(t))} ${rp(t.total)}`; m.buttons = [];
      return;
    }
    if (b === 'discard') { m.done = true; m.html = 'Draf dibuang. Tidak ada yang dicatat.'; m.buttons = []; return; }
    if (b.startsWith('fix:')) {
      const v = b.slice(4), d = m.draft, x = d.issues.shift();
      if (x.code === 'unknown_category') d.categoryId = v;
      if (x.code === 'ambiguous_amount') { const it = d.items[x.item]; it.price = Number(v); Object.assign(it, P.computeItem(it.qtyMilli, it.basis, it.price)); d.total = d.items.reduce((a, i) => a + i.subtotal, 0); }
      if (x.code === 'ambiguous_date') d.date = v;
      if (d.issues.length) { m.done = true; m.buttons = []; needsFix(d); return; }
      const t = save(d); m.done = false; m.draft = null; m.tx = t.id;
      m.html = recorded(t, 'Tercatat'); m.buttons = [{ id: 'cancel', label: 'Batalkan' }];
    }
  }

  // ── Events ─────────────────────────────────────────────────────────
  frame.addEventListener('click', (e) => {
    const el = e.target.closest('[data-action]'); if (!el) return;
    const a = el.dataset.action, sh = st.sheet;
    switch (a) {
      case 'mode': st.entryMode = sh.mode = el.dataset.v; sh.formErr = null; rerender(); setTimeout(() => frame.querySelector(sh.mode === 'text' ? '#e-text' : '#e-n-0')?.focus()); break;
      case 'parse': {
        if (!(sh.text || '').trim()) { sh.formErr = 'Tulis atau tempel dulu pengeluarannya.'; rerender(); break; }
        const d = P.parser.parse(sh.text, ctx());
        if (d.items.length > 100) { sh.formErr = 'Lebih dari 100 item. Pakai Impor di halaman Transaksi.'; rerender(); break; }
        draftToSheet(sh, d); sh.formErr = null; rerender(); break;
      }
      case 'fix': {
        const n = Number(el.dataset.n), x = sh.issues[n], v = el.dataset.v;
        if (x.code === 'ambiguous_amount') sh.items[x.item].price = v;
        if (x.code === 'ambiguous_unit') { sh.items[x.item].unit = v; sh.items[x.item].open = true; }
        if (x.code === 'unknown_category') sh.category = v;
        if (x.code === 'ambiguous_date') sh.date = v;
        sh.issues.splice(n, 1); rerender(); break;
      }
      case 'show-raw': sh.mode = 'text'; rerender(); break;
      case 'copy-prompt': navigator.clipboard?.writeText(P.mvp2.PROMPT).catch(() => {}); toast('Prompt disalin. Tempel di aplikasi AI bersama foto struk.'); break;
      case 'tg-link': st.tg = Object.assign(st.tg, { state: 'code', err: null }); rerender(); break;
      case 'tg-open': st.tg = Object.assign(st.tg, { state: 'linked', username: P.user(P.meId()).name.split(' ')[0].toLowerCase(), since: P.today() });
        st.chat = []; said(`Terhubung ke <strong>${esc(st.data.household.name)}</strong> sebagai ${esc(P.user(P.meId()).name)}. Coba kirim <code>teh 10k</code>.`); break;
      case 'tg-recap': st.tg.recap = el.dataset.v === 'on'; toast(st.tg.recap ? 'Rekap mingguan nyala' : 'Rekap mingguan mati'); break;
      case 'tg-unlink': st.sheet = { kind: 'confirm', title: 'Putuskan Telegram?', text: 'Chat ke bot tidak akan dicatat lagi sampai kamu menghubungkan ulang. Transaksi yang sudah tercatat tetap ada.', label: 'Putuskan', danger: true, confirm: 'tg-unlinked' }; rerender(); break;
      case 'tg-unlinked': st.tg = { state: 'none', recap: true }; st.sheet = null; toast('Telegram diputuskan'); break;
      case 'im-sample': st.imp.text = SAMPLE; rerender(); break;
      case 'im-next': if (loadImport()) st.imp.step = 2; rerender(); break;
      case 'im-back': st.imp.step = Math.max(1, st.imp.step - 1); st.imp.err = null; rerender(); break;
      case 'im-check': {
        const m = st.imp.mapping; st.imp.err = null;
        if (!m.includes('name') || !(m.includes('unit_price') || m.includes('line_total'))) { st.imp.err = 'Pilih kolom Nama barang dan salah satu kolom harga.'; rerender(); break; }
        st.imp.step = 3; rerender(); break;
      }
      case 'im-skip': { const r = Number(el.dataset.r); st.imp.skips[r] = !st.imp.skips[r]; rerender(); break; }
      case 'im-merge': st.imp.merges[el.dataset.g] = true; rerender(); break;
      case 'im-split': { const g = P.importPreview().groups.find((x) => x.key === el.dataset.g); (g.merged || []).forEach((k) => delete st.imp.merges[k]); rerender(); break; }
      case 'im-save': {
        const pv = P.importPreview(); let n = 0; const dates = [];
        P.mutate(() => pv.groups.forEach((g) => {
          const rows = g.rows.filter((r) => !r.skip); if (!rows.length) return;
          const items = rows.map((r, i) => { const c = P.computeItem(r.qtyMilli, r.basis, r.price); return { position: i + 1, name: r.name, qtyMilli: r.qtyMilli, unit: r.unit, basis: r.basis, unitPrice: c.unitPrice, subtotal: c.subtotal }; });
          st.data.transactions.push({ id: 't' + seq++, createdBy: P.meId(), version: 1, createdAt: new Date().toISOString(), date: g.date, categoryId: g.category, description: g.store || null, notes: null, items, total: items.reduce((x, i) => x + i.subtotal, 0) });
          n++; dates.push(g.date);
        }), { dates });
        st.imp.imported[st.imp.text.trim()] = { at: P.today(), rows: st.imp.rows.length };
        st.imp = Object.assign(st.imp, { step: 1, text: '', rows: [], cols: [], mapping: [], err: null, dupe: null });
        st.filters = { q: '', category: '', range: 'custom', from: dates.sort()[0], to: P.today() };
        location.hash = '#/transactions'; toast(n + ' transaksi diimpor'); break;
      }
      case 'bot-example': botSend(el.dataset.v); rerender(); scrollChat(); break;
      case 'bot-btn': botButton(Number(el.dataset.k), el.dataset.b); rerender(); scrollChat(); break;
    }
  });
  const scrollChat = () => setTimeout(() => { const l = frame.querySelector('#chat-log'); if (l) l.scrollTop = l.scrollHeight; });
  frame.addEventListener('input', (e) => {
    const t = e.target;
    if (t.dataset.ibind) { st.imp[t.dataset.ibind] = t.value; return; }
    if (t.dataset.ei !== undefined && st.sheet && st.sheet.issues) {
      const i = Number(t.dataset.ei), k = t.dataset.k, f = k === 'price' ? 'price' : k === 'name' ? 'name' : k === 'unit' ? 'unit' : null;
      const before = st.sheet.issues.length;
      st.sheet.issues = st.sheet.issues.filter((x) => !(x.item === i && x.field === f));
      if (st.sheet.issues.length !== before) rerender();
    }
  });
  frame.addEventListener('change', (e) => {
    const t = e.target;
    if (t.dataset.action === 'im-map') { st.imp.mapping[Number(t.dataset.i)] = t.value; return; }
    if (t.dataset.action === 'im-file' && t.files && t.files[0]) {
      const f = t.files[0];
      if (f.size > 1024 * 1024) { st.imp.err = 'File lebih dari 1 MB.'; rerender(); return; }
      if (/\.xlsx$/i.test(f.name)) { st.imp.err = 'XLSX dibaca di server (ADR-0028). Di prototipe, pakai CSV atau tempel dari spreadsheet.'; rerender(); return; }
      f.text().then((x) => { st.imp.text = x.replace(/^﻿/, ''); rerender(); });
    }
    if (st.sheet && st.sheet.issues && (t.dataset.sbind === 'category' || t.dataset.sbind === 'date')) {
      const f = t.dataset.sbind; st.sheet.issues = st.sheet.issues.filter((x) => x.field !== f); rerender();
    }
  });
  // Block saving a draft with open issues (SRS-DRF-002); runs before app.js's submit handler.
  frame.addEventListener('submit', (e) => {
    const f = e.target;
    if (f.dataset.action === 'bot-send') { e.preventDefault(); const i = f.querySelector('input'); if (i.value.trim()) { botSend(i.value); i.value = ''; rerender(); scrollChat(); frame.querySelector('#bot-in')?.focus(); } return; }
    if (f.dataset.action === 'entry-save' && st.sheet && st.sheet.issues && st.sheet.issues.length) {
      e.preventDefault(); e.stopImmediatePropagation();
      st.sheet.formErr = `Masih ada ${st.sheet.issues.length} hal yang perlu dicek.`; rerender();
      setTimeout(() => frame.querySelector('.issue-note')?.scrollIntoView({ block: 'center' }));
    }
  }, true);
})();
