/* MVP 3 screens (UX spec MVP 3): S-05 cards, S-06 type switch, S-21 Tren, S-22 Periode
   anggaran, S-23..S-25 Dapur (Menu, Resep, Belanja), S-26 Pengingat. Mock data only:
   numbers that follow a rule are computed here with the rule (BR-034, BR-037); the rest is
   sample content. Prototype JS is throwaway (ADR-0014). */
(function (root) {
  'use strict';
  const P = root.P, S = P.screens, I = P.icon, esc = P.esc, rp = P.formatIDR;

  // ── Mock state (before app.js renders) ─────────────────────────────
  const MEALS = [['sarapan', 'Sarapan'], ['siang', 'Makan siang'], ['malam', 'Makan malam']];
  Object.assign(P.st, {
    m3: {
      incomes: [
        { id: 'in1', date: '2026-11-25', amount: 7500000, category: 'Gaji', note: 'Gaji November', by: 'ani' },
        { id: 'in2', date: '2026-11-10', amount: 500000, category: 'Usaha', note: 'Jualan kue', by: 'budi' },
      ],
      incomeCats: ['Gaji', 'Usaha', 'Lainnya'],
      startDay: 1, pendingDay: null,
      dismissed: {},
      // spending of the 11 closed periods before this one (sample), oldest first
      history: [2650000, 2810000, 2590000, 2720000, 3050000, 2880000, 2700000, 2930000, 2610000, 2700000, 2900000],
      oneOffs: [0, 0, 0, 0, 450000, 0, 0, 0, 0, 0, 900000],
      trendCat: '',
      recipes: [
        { id: 'r1', name: 'Sayur asem', servings: 4, ingredients: [['Kacang panjang', 1, 'ikat'], ['Jagung', 2, 'pcs'], ['Asam', 1, 'bungkus']], notes: '' },
        { id: 'r2', name: 'Ayam goreng', servings: 4, ingredients: [['Ayam', 1, 'kg'], ['Minyak', 0.25, 'liter'], ['Bawang putih', 1, 'pcs']], notes: 'Ungkep dulu 20 menit.' },
        { id: 'r3', name: 'Telur dadar', servings: 2, ingredients: [['Telur', 0.25, 'kg'], ['Daun bawang', 1, 'ikat']], notes: '' },
      ],
      plan: { '2026-11-23': { siang: [['r1', 4]], malam: [['Mie goreng', 0]] }, '2026-11-24': { sarapan: [['r3', 2]], siang: [['r2', 4]] }, '2026-11-25': { siang: [['r1', 4]] } },
      sections: ['Pasar', 'Minimarket', 'Buah', 'Lainnya'],
      itemSection: { 'kacang panjang': 'Pasar', jagung: 'Pasar', asam: 'Pasar', ayam: 'Pasar', minyak: 'Minimarket', 'bawang putih': 'Pasar', telur: 'Pasar', 'daun bawang': 'Pasar', 'le mineral': 'Minimarket', beras: 'Pasar', 'teh pucuk': 'Minimarket' },
      list: { from: '2026-11-23', to: '2026-11-29', date: '2026-11-28', ticks: {}, skipped: {} },
      monthly: [['Le Mineral', 'Minimarket', 75000, 3], ['Beras', 'Pasar', 150000, 1], ['Telur', 'Pasar', 112000, 4], ['Teh Pucuk', 'Minimarket', 28000, 4]],
      kitchenTab: 'menu', shopTab: 'list', recipeOpen: null,
      reminders: { menu: false, menuTime: '06:00', shopping: false, target: false, budget: false },
    },
  });
  const m3 = () => P.st.m3;
  const short = (iso) => P.fmtDate(iso).replace(/ \d{4}$/, '');

  // ── Rules used by the screens ──────────────────────────────────────
  /** Last unit price of an item in a unit (BR-031 data), or null. */
  function lastPrice(name, unit) {
    const key = name.toLowerCase();
    let best = null;
    P.txs().forEach((t) => t.items.forEach((it) => {
      if (it.name.toLowerCase() === key && (it.unit || 'pcs') === unit && (!best || t.date >= best.date)) best = { date: t.date, price: it.unitPrice };
    }));
    return best && best.price;
  }
  /** SRS-RES-002: Σ quantity × last price; ingredients without a price are listed apart. */
  function recipeCost(r, servings) {
    const f = (servings || r.servings) / r.servings;
    let sum = 0; const missing = [];
    r.ingredients.forEach(([n, q, u]) => { const p = lastPrice(n, u); if (p == null) missing.push(n); else sum += Math.round(q * f * p); });
    return { sum, missing };
  }
  /** BR-034 forecast on the sample history and this period's actual. */
  function forecast() {
    const today = P.today(), per = P.periodOf(today);
    const first = P.periodFirst(per), last = P.periodLast(per);
    const days = (a, b) => Math.round((new Date(b) - new Date(a)) / 864e5) + 1;
    const A = P.txs().filter((t) => t.date >= first && t.date <= today).reduce((s, t) => s + t.total, 0);
    const h = m3().history.slice(-3), o = m3().oneOffs.slice(-3), hd = [31, 30, 31];
    const r = (h.reduce((a, b) => a + b, 0) - o.reduce((a, b) => a + b, 0)) / hd.reduce((a, b) => a + b, 0);
    const d = days(today, last) - 1;
    const F = A + Math.round(r * d);
    const budget = (P.budget(per) || {}).amount ?? null;
    return { A, r: Math.round(r), d, F, budget, last, excluded: o.reduce((a, b) => a + b, 0) };
  }
  function incomeOf() {
    const per = P.periodOf(P.today()), first = P.periodFirst(per), last = P.periodLast(per);
    const inc = m3().incomes.filter((x) => x.date >= first && x.date <= last).reduce((s, x) => s + x.amount, 0);
    const sp = P.txs().filter((t) => t.date >= first && t.date <= P.today()).reduce((s, t) => s + t.total, 0);
    return { inc, sp, net: inc - sp, rate: inc ? Math.round(((inc - sp) / inc) * 1000) / 10 : null };
  }
  /** BR-035 findings (sample subjects; numbers from the forecast where it applies). */
  function findings() {
    const f = forecast(), out = [];
    if (f.budget != null && f.F > f.budget) {
      const left = Math.max(f.budget - f.A, 0), per = Math.max(f.d, 1);
      out.push({ code: 'forecast_over_budget', title: 'Perkiraan di atas anggaran', line: `Perkiraan akhir periode ${rp(f.F)}, anggaran ${rp(f.budget)}.`, tip: `Supaya pas, maksimal ${rp(Math.floor(left / per))}/hari sampai ${short(f.last)}.` });
    }
    out.push({ code: 'category_rise', title: 'Belanja Dapur naik', line: 'Rp1.200.000 sejauh ini, 30% di atas biasanya (Rp920.000). Terbanyak: minyak, telur.', tip: 'Cek rencana belanja bulanan sebelum ke pasar.' });
    out.push({ code: 'frequent_item', title: 'Teh sering dibeli', line: 'Teh 12× periode ini = Rp180.000.', tip: 'Kemasan besar biasanya lebih hemat.' });
    out.push({ code: 'price_rise', title: 'Harga telur naik', line: 'Telur naik 15% (Rp26.000 → Rp30.000/kg).', tip: 'Bandingkan dengan toko lain minggu ini.' });
    const inc = incomeOf();
    if (inc.inc) out.push({ code: 'savings', title: 'Sisa dari pemasukan', line: `Sisa ${rp(inc.net)} dari pemasukan (${inc.rate.toLocaleString('id-ID')}%).`, tip: 'Pindahkan sebagian ke tabungan di awal periode.' });
    return out.filter((x) => !m3().dismissed[x.code]);
  }

  // ── S-05 cards ─────────────────────────────────────────────────────
  function overviewCards() {
    const inc = incomeOf(), f = forecast(), fs = findings().slice(0, 3);
    const incomeCard = inc.inc
      ? `<section class="card"><div class="card-head"><h2>Pemasukan & sisa</h2><a class="link" href="#/transactions?income">Lihat</a></div>
          <dl class="u-m-0"><div class="kv"><dt>Pemasukan</dt><dd class="num income">+${rp(inc.inc)}</dd></div><div class="kv"><dt>Pengeluaran</dt><dd class="num">${rp(inc.sp)}</dd></div>
          <div class="kv"><dt>Sisa</dt><dd class="num t-heading">${rp(inc.net)}</dd></div><div class="kv"><dt>Rasio sisa</dt><dd class="num">${inc.rate.toLocaleString('id-ID')}%</dd></div></dl></section>`
      : `<section class="card"><div class="card-head"><h2>Pemasukan & sisa</h2></div><p class="small muted u-m-0">Belum ada pemasukan periode ini.</p>
          <div class="u-mt-3"><a class="btn btn-secondary btn-sm" href="#/overview?income">${I('plus')}Catat pemasukan</a></div></section>`;
    const over = f.budget != null && f.F > f.budget;
    const fc = `<section class="card"><div class="card-head"><h2>Perkiraan akhir periode</h2></div>
      <p class="insight ${over ? 'warn' : 'ok'}">${I(over ? 'alert' : 'check')}<span>${rp(f.F)}</span></p>
      <p class="small muted u-m-0">${f.budget == null ? 'Belum ada anggaran.' : over ? `Di atas anggaran ${rp(f.budget)}.` : `Anggaran ${rp(f.budget)} · aman ${rp(f.budget - f.F)}.`}</p>
      <details class="u-mt-2"><summary class="link">Dari mana angka ini?</summary>
        <p class="xs muted">Terpakai sejauh ini ${rp(f.A)} + ${f.d} hari × rata-rata harian 3 periode terakhir ${rp(f.r)} (pengeluaran besar ${rp(f.excluded)} tidak dihitung) = ${rp(f.F)}.</p></details></section>`;
    const cards = fs.map((x) => `<article class="insight-card" aria-label="${esc(x.title)}"><div class="grow"><h3 class="t-label u-m-0">${I('info', 'class="ic-sm"')} ${esc(x.title)}</h3>
        <p class="small u-m-0 u-mt-1">${x.line}</p><p class="small muted u-m-0">${x.tip}</p></div>
        <button class="btn btn-ghost btn-sm" data-action="m3-dismiss" data-v="${x.code}">Sembunyikan</button></article>`).join('');
    const ins = `<section class="card"><div class="card-head"><h2>Temuan</h2></div>${fs.length ? `<div class="stack u-gap-2">${cards}</div>` : '<p class="small muted u-m-0">Tidak ada temuan baru.</p>'}</section>`;
    return `<div class="grid-2">${incomeCard}${fc}</div>${ins}`;
  }

  // ── S-06 type switch and income form ──────────────────────────────
  function typeSwitch(sh) {
    if (sh.editingId) return '';
    const t = sh.type || 'expense';
    return `<div class="seg seg-block u-mb-2" role="group" aria-label="Jenis transaksi">
      <button type="button" data-action="m3-type" data-v="expense" aria-pressed="${t === 'expense'}">Pengeluaran</button>
      <button type="button" data-action="m3-type" data-v="income" aria-pressed="${t === 'income'}">Pemasukan</button></div>`;
  }
  function incomeForm(sh) {
    const opts = m3().incomeCats.map((c) => `<option ${sh.incomeCat === c ? 'selected' : ''}>${esc(c)}</option>`).join('');
    return `<form class="form" data-action="m3-income-save" novalidate>
      <div class="field"><label for="i-amt">Jumlah</label><input class="input" id="i-amt" inputmode="decimal" placeholder="mis. 5jt" value="${esc(sh.incomeAmt || '')}" data-m3="incomeAmt">${sh.incomeErr ? `<span class="error-text">${sh.incomeErr}</span>` : ''}</div>
      <div class="field"><label for="i-cat">Kategori pemasukan</label><select class="select" id="i-cat" data-m3="incomeCat">${opts}</select></div>
      <div class="field"><label for="i-date">Tanggal</label><input class="input" type="date" id="i-date" value="${sh.date || P.today()}" data-m3="incomeDate"></div>
      <div class="field"><label for="i-note">Catatan (opsional)</label><input class="input" id="i-note" value="${esc(sh.incomeNote || '')}" data-m3="incomeNote"></div>
      <p class="xs muted u-m-0">Pemasukan tidak dihitung sebagai pengeluaran atau target mingguan.</p>
      <button class="btn btn-primary btn-block" type="submit">Simpan pemasukan</button></form>`;
  }

  // ── S-21 Tren ──────────────────────────────────────────────────────
  function trendSeries() {
    const cur = P.periodOf(P.today());
    const curActual = P.txs().filter((t) => t.date >= P.periodFirst(cur) && t.date <= P.today()).reduce((s, t) => s + t.total, 0);
    const vals = m3().history.concat([curActual]);
    return vals.map((v, i) => ({ period: P.addPeriod(cur, i - vals.length + 1), value: v, current: i === vals.length - 1 }));
  }
  function trendChart(series) {
    const W = 640, H = 220, pad = 28, n = series.length, max = Math.max(...series.map((s) => s.value)) * 1.1;
    const closed = series.filter((s) => !s.current), avg = Math.round(closed.reduce((a, s) => a + s.value, 0) / closed.length);
    const bw = (W - pad * 2) / n, y = (v) => H - pad - (v / max) * (H - pad * 2);
    const bars = series.map((s, i) => `<rect class="bar${s.current ? ' current' : ''}" x="${pad + i * bw + 4}" y="${y(s.value)}" width="${bw - 8}" height="${H - pad - y(s.value)}"><title>${P.fmtPeriod(s.period)}: ${rp(s.value)}${s.current ? ' (berjalan)' : ''}</title></rect>`).join('');
    const labels = series.map((s, i) => `<text x="${pad + i * bw + bw / 2}" y="${H - 8}" text-anchor="middle">${P.fmtPeriod(s.period).slice(0, 3)}</text>`).join('');
    return { avg, svg: `<div class="chart"><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Pengeluaran per periode, 12 periode terakhir; angkanya ada di tabel">
      <g class="grid"><line x1="${pad}" x2="${W - pad}" y1="${y(0)}" y2="${y(0)}"/></g>${bars}
      <line class="pace" x1="${pad}" x2="${W - pad}" y1="${y(avg)}" y2="${y(avg)}"><title>Rata-rata ${rp(avg)}</title></line>
      <g class="axis">${labels}</g></svg>
      <div class="legend"><span><span class="sw"></span>Pengeluaran</span><span><span class="sw pace"></span>Rata-rata periode selesai</span></div></div>` };
  }
  S.trends = () => {
    const series = trendSeries(), c = trendChart(series);
    const cats = P.st.data.categories.filter((x) => !x.archived).map((x) => `<option value="${x.id}" ${m3().trendCat === x.id ? 'selected' : ''}>${esc(x.name)}</option>`).join('');
    const rows = series.slice().reverse().map((s) => `<tr class="${s.current ? 'is-current' : ''}"><td>${P.fmtPeriod(s.period)}${s.current ? ' <span class="badge badge-info">berjalan</span>' : ''}</td><td class="r">${rp(s.value)}</td><td class="r">${s.current ? '—' : (s.value >= c.avg ? '+' : '') + Math.round(((s.value - c.avg) / c.avg) * 1000) / 10 + '%'}</td></tr>`).join('');
    const tabs = `<div class="seg" role="tablist"><a class="u-no-underline" role="tab" href="#/reports/weekly"><button tabindex="-1" aria-pressed="false">Mingguan</button></a>
      <a class="u-no-underline" role="tab" href="#/reports/monthly/2026-11"><button tabindex="-1" aria-pressed="false">Bulanan</button></a>
      <a class="u-no-underline" role="tab" href="#/reports/trends"><button tabindex="-1" aria-pressed="true">Tren</button></a></div>`;
    const body = `${tabs}<section class="card"><div class="card-head"><h2>Pengeluaran per periode</h2>
        <div class="field u-m-0"><label class="sr-only" for="tr-cat">Kategori</label><select class="select" id="tr-cat" data-m3="trendCat"><option value="">Semua kategori</option>${cats}</select></div></div>
        ${c.svg}<p class="xs muted u-mt-2">Rata-rata periode selesai ${rp(c.avg)}.${m3().trendCat ? ' (Prototipe: angka kategori memakai pola yang sama.)' : ''}</p></section>
      <section class="card"><div class="card-head"><h2>Tabel periode</h2></div><div class="table-wrap"><table class="data"><thead><tr><th>Periode</th><th class="r">Pengeluaran</th><th class="r">vs rata-rata</th></tr></thead><tbody>${rows}</tbody></table></div></section>`;
    return P.shell('reports', 'Laporan', body);
  };

  // ── S-22 Periode anggaran (section on S-15) ────────────────────────
  function periodSection() {
    const s = m3(), owner = P.isOwner();
    const opts = Array.from({ length: 28 }, (_, i) => i + 1).map((d) => `<option value="${d}" ${(s.pendingDay ?? s.startDay) === d ? 'selected' : ''}>${d}</option>`).join('');
    let notice = '';
    if (s.pendingDay && s.pendingDay !== s.startDay) {
      // BR-033 on the prototype's period (Nov 2026, start day 1): transition from 1 Dec to the day before the first new start date
      const tEnd = s.pendingDay === 1 ? null : `2026-12-${String(s.pendingDay - 1).padStart(2, '0')}`;
      const days = tEnd ? s.pendingDay - 1 : 0;
      const sug = tEnd ? Math.round((((P.budget(P.periodOf(P.today())) || {}).amount || 0) * days) / 30 / 1000) * 1000 : 0;
      notice = tEnd
        ? `<div class="notice notice-info">${I('calendar')}<div><strong>Berlaku setelah ${P.fmtDate(P.periodLast(P.periodOf(P.today())))}.</strong><br>Periode transisi ${P.fmtRange('2026-12-01', tEnd)} (${days} hari), saran anggaran ${rp(sug)}. Lalu tiap tanggal ${s.pendingDay}.</div></div>`
        : '';
    }
    return `<section class="card form"><div class="card-head"><h2>Periode anggaran</h2></div>
      <div class="field"><label for="h-sd">Mulai tiap tanggal</label><select class="select" id="h-sd" data-m3="pendingDay" ${owner ? '' : 'disabled'}>${opts}</select>
        <span class="help">Misalnya tanggal gajian. Periode yang sudah berjalan tidak berubah.</span></div>
      ${notice}${owner && s.pendingDay && s.pendingDay !== s.startDay ? `<div class="row u-gap-2"><button class="btn btn-primary" data-action="toast" data-msg="Perubahan periode dijadwalkan">Simpan</button><button class="btn btn-secondary" data-action="m3-period-cancel">Batalkan perubahan</button></div>` : ''}</section>`;
  }

  // ── S-23..S-25 Dapur ───────────────────────────────────────────────
  function dishLabel([v, n]) {
    const r = m3().recipes.find((x) => x.id === v);
    return r ? `${esc(r.name)} <span class="muted">(${n} porsi)</span>` : esc(v);
  }
  function dayCost(date) {
    const p = m3().plan[date] || {}; let sum = 0, missing = 0;
    Object.values(p).flat().forEach(([v, n]) => { const r = m3().recipes.find((x) => x.id === v); if (r) { const c = recipeCost(r, n); sum += c.sum; missing += c.missing.length; } });
    return { sum, missing };
  }
  function menuTab() {
    const ws = P.mondayOf(P.today());
    const days = Array.from({ length: 7 }, (_, i) => P.addDays(ws, i));
    const head = `<tr><th scope="col">Hari</th>${MEALS.map(([, l]) => `<th scope="col">${l}</th>`).join('')}<th scope="col" class="r">Perkiraan</th></tr>`;
    const rows = days.map((d) => {
      const p = m3().plan[d] || {}, c = dayCost(d);
      const cells = MEALS.map(([k]) => `<td>${(p[k] || []).map((x) => `<div>${dishLabel(x)}</div>`).join('') || `<button class="link xs" data-action="m3-add-dish" data-d="${d}" data-m="${k}">+ Tambah</button>`}</td>`).join('');
      return `<tr class="${d === P.today() ? 'is-current' : ''}"><th scope="row">${P.fmtDay(d).split(',')[0]}<div class="xs muted">${short(d)}</div></th>${cells}<td class="r">${c.sum ? rp(c.sum) : '—'}${c.missing ? `<div class="xs muted">${c.missing} harga belum ada</div>` : ''}</td></tr>`;
    }).join('');
    const stacked = days.map((d) => {
      const p = m3().plan[d] || {}, c = dayCost(d);
      return `<div class="day-card${d === P.today() ? ' is-today' : ''}"><div class="row between"><strong>${P.fmtDay(d).split(',')[0]} <span class="muted xs">${short(d)}</span></strong><span class="num small">${c.sum ? rp(c.sum) : '—'}</span></div>
        ${MEALS.map(([k, l]) => `<div class="kv"><dt>${l}</dt><dd>${(p[k] || []).map(dishLabel).join(', ') || `<button class="link xs" data-action="m3-add-dish" data-d="${d}" data-m="${k}">+ Tambah</button>`}</dd></div>`).join('')}</div>`;
    }).join('');
    return `<section class="card"><div class="card-head card-head-wrap"><h2>Menu ${P.fmtRange(days[0], days[6])}</h2>
        <div class="row u-gap-2 wrap"><button class="btn btn-secondary btn-sm" data-action="toast" data-msg="Menu disalin ke minggu depan">${I('copy')}Salin ke minggu depan</button>
        <button class="btn btn-primary btn-sm" data-action="m3-shop-from-menu">${I('basket')}Buat daftar belanja</button></div></div>
      <div class="table-wrap desktop-only"><table class="data week-grid"><caption class="sr-only">Menu per hari dan waktu makan</caption><thead>${head}</thead><tbody>${rows}</tbody></table></div>
      <dl class="stack u-gap-2 mobile-only u-m-0">${stacked}</dl></section>`;
  }
  function recipesTab() {
    const owner = P.isOwner();
    const list = m3().recipes.map((r) => {
      const c = recipeCost(r);
      const open = m3().recipeOpen === r.id;
      return `<div class="list-row"><div class="grow"><span class="title">${esc(r.name)}</span><span class="meta">${r.servings} porsi · ${r.ingredients.length} bahan · perkiraan ${rp(c.sum)}${c.missing.length ? ` · ${c.missing.length} harga belum ada` : ''}</span>
        ${open ? `<ul class="small u-mt-1">${r.ingredients.map(([n, q, u]) => { const p = lastPrice(n, u); return `<li>${esc(n)} ${String(q).replace('.', ',')} ${esc(u)} — ${p == null ? '<span class="muted">harga belum ada</span>' : rp(Math.round(q * p))}</li>`; }).join('')}</ul>${r.notes ? `<p class="xs muted">${esc(r.notes)}</p>` : ''}` : ''}</div>
        <button class="btn btn-ghost btn-sm" data-action="m3-recipe" data-v="${r.id}" aria-expanded="${open}">${open ? 'Tutup' : 'Lihat'}</button></div>`;
    }).join('');
    return `<section class="card"><div class="card-head"><h2>Resep</h2>${owner ? `<button class="btn btn-primary btn-sm" data-action="toast" data-msg="Form resep (nama, porsi, bahan) dibuka">${I('plus')}Resep</button>` : ''}</div>
      ${owner ? '' : `<div class="notice notice-info u-mb-2">${I('info')}<span>Resep dikelola pemilik. Kamu tetap bisa memakainya di menu.</span></div>`}
      <div class="list">${list}</div></section>`;
  }
  /** SRS-SHP-001: ingredients of the planned meals in the range, summed by name + unit. */
  function listLines() {
    const l = m3().list, acc = {};
    Object.entries(m3().plan).filter(([d]) => d >= l.from && d <= l.to).forEach(([, meals]) => Object.values(meals).flat().forEach(([v, n]) => {
      const r = m3().recipes.find((x) => x.id === v); if (!r) return;
      r.ingredients.forEach(([name, q, u]) => { const k = name.toLowerCase() + '|' + u; acc[k] = acc[k] || { name, unit: u, qty: 0 }; acc[k].qty += q * (n / r.servings); });
    }));
    return Object.values(acc).map((x) => {
      const p = lastPrice(x.name, x.unit);
      // BR-037: a purchase recorded in the range ticks the line
      const bought = P.txs().find((t) => t.date >= l.from && t.date <= l.to && t.items.some((it) => it.name.toLowerCase() === x.name.toLowerCase()));
      const actual = bought && bought.items.find((it) => it.name.toLowerCase() === x.name.toLowerCase()).subtotal;
      return Object.assign(x, { est: p == null ? null : Math.round(x.qty * p), section: m3().itemSection[x.name.toLowerCase()] || 'Lainnya', bought: !!bought || !!l.ticks[x.name], actual, skipped: !!l.skipped[x.name] });
    });
  }
  function shopTab() {
    const tab = m3().shopTab;
    const tabs = `<div class="seg u-mb-3" role="tablist"><button role="tab" data-action="m3-shoptab" data-v="list" aria-pressed="${tab === 'list'}">Daftar</button><button role="tab" data-action="m3-shoptab" data-v="plan" aria-pressed="${tab === 'plan'}">Rencana bulanan</button></div>`;
    if (tab === 'list') {
      const lines = listLines(), l = m3().list;
      const by = m3().sections.map((s) => [s, lines.filter((x) => x.section === s)]).filter(([, xs]) => xs.length);
      const open = lines.filter((x) => !x.bought && !x.skipped);
      const est = open.reduce((a, x) => a + (x.est || 0), 0);
      const body = by.map(([s, xs]) => `<h3 class="t-label u-mt-3">${esc(s)}</h3><ul class="tick-list">${xs.map((x) => `<li class="${x.bought ? 'done' : ''}${x.skipped ? ' skipped' : ''}">
          <label><input type="checkbox" data-action="m3-tick" data-v="${esc(x.name)}" ${x.bought ? 'checked' : ''}> <span>${esc(x.name)} ${String(Math.round(x.qty * 100) / 100).replace('.', ',')} ${esc(x.unit)}</span></label>
          <span class="num small">${x.bought && x.actual ? rp(x.actual) : x.est == null ? '<span class="muted">harga belum ada</span>' : '±' + rp(x.est)}</span>
          ${x.bought ? '' : `<button class="btn btn-ghost btn-sm" data-action="m3-skip" data-v="${esc(x.name)}">${x.skipped ? 'Perlu' : 'Tidak perlu'}</button>`}</li>`).join('')}</ul>`).join('');
      return tabs + `<section class="card"><div class="card-head card-head-wrap"><h2>Daftar ${P.fmtRange(l.from, l.to)}</h2><span class="badge badge-info">Belanja ${short(l.date)}</span></div>
        ${body}<p class="small u-mt-3"><strong>${open.length} belum dibeli</strong> · perkiraan ${rp(est)}</p>
        <p class="xs muted">Barang tercentang otomatis kalau pembeliannya dicatat di Transaksi.</p></section>`;
    }
    // SRS-SHP-005/006: planned amount, times, expected unit price, purchases this period
    const per = P.periodOf(P.today()), first = P.periodFirst(per), last = P.periodLast(per);
    const items = m3().monthly.map(([name, sec, amount, times]) => {
      const buys = []; P.txs().filter((t) => t.date >= first && t.date <= last).forEach((t) => t.items.forEach((it) => { if (it.name.toLowerCase() === name.toLowerCase()) buys.push(it); }));
      const used = buys.slice(0, times), spent = used.reduce((a, it) => a + it.subtotal, 0), exp = Math.round(amount / times);
      const lastBuy = used[used.length - 1];
      return { name, sec, amount, times, exp, n: used.length, spent, lastPrice: lastBuy && lastBuy.unitPrice };
    });
    const secs = [...new Set(items.map((x) => x.sec))];
    const rows = secs.map((s) => {
      const xs = items.filter((x) => x.sec === s);
      const planned = xs.reduce((a, x) => a + x.amount, 0), spent = xs.reduce((a, x) => a + x.spent, 0);
      return `<h3 class="t-label u-mt-3">${esc(s)} <span class="muted xs">rencana ${rp(planned)} · terpakai ${rp(spent)}</span></h3>
        <ul class="tick-list">${xs.map((x) => `<li><span class="grow">${esc(x.name)} <span class="muted xs">${rp(x.amount)} (${x.times}) · ±${rp(x.exp)}/beli</span></span>
          <span class="times" aria-label="${x.n} dari ${x.times} dibeli">${'✅'.repeat(x.n)}${'❌'.repeat(x.times - x.n)}</span>
          <span class="num small">${x.lastPrice ? rp(x.lastPrice) + (x.lastPrice > x.exp ? ` <span class="badge badge-warn">↑${rp(x.lastPrice - x.exp)}</span>` : '') : '—'}</span></li>`).join('')}</ul>`;
    }).join('');
    const tp = items.reduce((a, x) => a + x.amount, 0), ts = items.reduce((a, x) => a + x.spent, 0);
    return tabs + `<section class="card"><div class="card-head card-head-wrap"><h2>Rencana belanja ${P.fmtPeriod(per)}</h2><button class="btn btn-secondary btn-sm" data-action="toast" data-msg="Form barang rencana dibuka">${I('plus')}Barang</button></div>
      ${rows}<p class="small u-mt-3"><strong>Total</strong> rencana ${rp(tp)} · terpakai ${rp(ts)} · sisa ${rp(tp - ts)}</p></section>`;
  }
  S.kitchen = (tab) => {
    const t = tab || m3().kitchenTab;
    const tabs = `<div class="seg" role="tablist">${[['menu', 'Menu'], ['recipes', 'Resep'], ['shopping', 'Belanja']].map(([k, l]) => `<a class="u-no-underline" role="tab" href="#/kitchen/${k}"><button tabindex="-1" aria-pressed="${t === k}">${l}</button></a>`).join('')}</div>`;
    const body = tabs + (t === 'recipes' ? recipesTab() : t === 'shopping' ? shopTab() : menuTab());
    return P.shell('kitchen', 'Dapur', body);
  };

  // ── S-26 Pengingat (card on S-16) ──────────────────────────────────
  function remindersCard() {
    const r = m3().reminders, linked = P.st.tg && P.st.tg.state === 'linked';
    if (!linked) return `<section class="card"><div class="card-head"><h2>Pengingat</h2></div><p class="small muted u-m-0">Hubungkan Telegram untuk menerima pengingat lewat chat.</p></section>`;
    const row = (k, label, extra) => `<div class="list-row"><div class="grow"><span class="title title-wrap">${label}</span>${extra || ''}</div>
      <div class="seg" role="group" aria-label="${label}"><button type="button" data-action="m3-rem" data-k="${k}" data-v="1" aria-pressed="${!!r[k]}">Nyala</button><button type="button" data-action="m3-rem" data-k="${k}" data-v="0" aria-pressed="${!r[k]}">Mati</button></div></div>`;
    return `<section class="card"><div class="card-head"><h2>Pengingat</h2></div><p class="small muted u-m-0">Dikirim lewat chat Telegram. Semua mati sampai kamu nyalakan.</p>
      <div class="list u-mt-2">${row('menu', 'Menu hari ini', r.menu ? `<label class="meta" for="rm-t">Jam <input class="input input-sm" type="time" id="rm-t" value="${r.menuTime}" data-m3="menuTime"></label>` : '<span class="meta">Setiap pagi, kalau ada menu</span>')}
      ${row('shopping', 'Belanja', '<span class="meta">Jam 07.00 di tanggal belanja</span>')}
      ${row('target', 'Target minggu terlampaui', '<span class="meta">Sekali per minggu</span>')}
      ${row('budget', 'Anggaran periode terlampaui', '<span class="meta">Sekali per periode</span>')}</div></section>`;
  }

  P.mvp3 = { overviewCards, typeSwitch, incomeForm, periodSection, remindersCard, findings, forecast, incomeOf, recipeCost, listLines, MEALS };
})(window);
