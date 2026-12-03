/* MVP 2 screens (UX spec MVP 2): S-06 text mode, S-16 Telegram card, S-19 Impor, S-20 bot. */
(function (root) {
  'use strict';
  const P = root.P, S = P.screens, I = P.icon;
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const rp = P.formatIDR;
  const catName = (id) => (P.cat(id) || { name: id }).name;

  // MVP 2 prototype state (before app.js renders for the first time)
  Object.assign(P.st, {
    tg: { state: 'none', recap: true }, chat: [], entryMode: 'form',
    imp: { step: 1, text: '', defaultDate: P.today(), cols: [], mapping: [], rows: [], skips: {}, merges: {}, err: null, dupe: null, imported: {} },
  });

  const PROMPT = 'Ubah foto struk ini menjadi tabel Markdown dengan kolom: nama | jumlah | satuan | harga | total. Satu baris per barang. Angka ditulis tanpa "Rp". Diskon ditulis sebagai baris sendiri "DISKON" dengan angka negatif di kolom total, tepat di bawah barangnya. Tambahkan baris "TOTAL" berisi total struk di akhir. Jangan tambahkan teks lain.';

  // ── Issue copy (BR-021) ────────────────────────────────────────────
  function issueText(x) {
    switch (x.code) {
      case 'ambiguous_amount': return x.choices.length === 2 && x.choices[1] === x.choices[0] * 1000 ? `${rp(x.choices[0])} atau ${rp(x.choices[1])}?` : 'Ada beberapa harga. Pakai yang mana?';
      case 'missing_amount': return 'Harga belum ada.';
      case 'missing_name': return 'Nama barang belum ada.';
      case 'ambiguous_unit': return 'Satuannya apa?';
      case 'ambiguous_discount': return `Diskon ${rp(x.amount)} lebih besar dari harga barang di atasnya.`;
      case 'unknown_category': return `Kategori “${esc(x.text)}” tidak ditemukan.${x.choices.length ? ' Maksudnya:' : ''}`;
      case 'missing_category': return 'Pilih kategori.';
      case 'future_date': return 'Tanggal tidak boleh di masa depan.';
      case 'ambiguous_date': return 'Ada dua tanggal. Pakai yang mana?';
      case 'out_of_range': return 'Tanggal terlalu lama.';
      case 'unparsed_line': return `Baris tidak terbaca: “${esc(x.text)}”`;
      case 'columns_guessed': return 'Kolom ditebak: ' + x.mapping.map((k) => COL_LABEL[k] || k).join(' · ') + '. Sudah benar?';
      case 'too_many_items': return 'Lebih dari 100 item. Pakai Impor.';
      default: return x.code;
    }
  }
  function choiceLabel(x, v) {
    if (x.code === 'ambiguous_amount') return 'Pakai ' + rp(v);
    if (x.code === 'unknown_category') return catName(v);
    if (x.code === 'ambiguous_date') return P.fmtDate(v);
    return String(v);
  }
  /** IssueNote molecule: text + icon under the field, with fix pills. */
  function issueNote(x, n) {
    const pills = (x.choices || []).map((v) => `<button type="button" class="pill" data-action="fix" data-n="${n}" data-v="${esc(v)}">${esc(choiceLabel(x, v))}</button>`).join('');
    const extra = x.code === 'unparsed_line' ? `<button type="button" class="pill" data-action="fix" data-n="${n}" data-v="">Abaikan</button>`
      : x.code === 'columns_guessed' ? `<button type="button" class="pill" data-action="fix" data-n="${n}" data-v="ok">Benar</button>` : '';
    return `<div class="issue-note" id="issue-${n}">${I('alert', 'class="ic-sm"')}<div class="grow"><span>${issueText(x)}</span>${pills || extra ? `<div class="pills u-mt-1">${pills}${extra}</div>` : ''}</div></div>`;
  }
  /** Issues of one item field (index in sh.issues kept for the fix action). */
  function issuesFor(sh, item, field) {
    return (sh.issues || []).map((x, n) => [x, n]).filter(([x]) => x.item === item && (field === '*' || x.field === field)).map(([x, n]) => issueNote(x, n)).join('');
  }
  function sheetIssues(sh, fields) {
    return (sh.issues || []).map((x, n) => [x, n]).filter(([x]) => x.item == null && fields.includes(x.field)).map(([x, n]) => issueNote(x, n)).join('');
  }
  function draftBanner(sh) {
    if (!sh.draft) return '';
    const n = (sh.issues || []).length;
    const warn = (sh.warnings || []).map((w) => w.code === 'total_mismatch'
      ? `<div class="notice notice-warn">${I('alert')}<span>Struk ${rp(w.stated)} · tercatat ${rp(w.total)} · selisih ${rp(Math.abs(w.diff))}</span></div>`
      : `<div class="notice notice-warn">${I('alert')}<span>Mungkin dobel dengan ${esc(w.title)} ${rp(w.total)} pada ${P.fmtDate(w.date)}.</span></div>`).join('');
    const head = n
      ? `<div class="notice notice-warn">${I('alert')}<span><strong>${n} hal perlu dicek</strong> sebelum disimpan.</span></div>`
      : `<div class="notice notice-info">${I('check')}<span>Terbaca ${sh.items.length} item. Periksa lalu simpan.</span></div>`;
    return `<div class="stack u-gap-2">${head}${warn}</div>`;
  }
  /** S-06 text mode panel. */
  function textPanel(sh) {
    return `<div class="stack-md">
      <div class="field"><label for="e-text">Tulis atau tempel pengeluaran</label>
        <textarea class="textarea textarea-entry" id="e-text" data-sbind="text" placeholder="ayam setengah kilo 24k&#10;telur 2kg @28k">${esc(sh.text || '')}</textarea>
        <span class="help">Contoh: <code>teh 10k, gula 15k</code> · <code>bakso 25k kemarin</code> · <code>kopi 18k #makan</code>. Satu baris satu barang.</span></div>
      <details class="more"><summary>Format tabel Lumbung <span class="muted">(untuk struk)</span></summary>
        <div class="stack u-gap-2 u-mt-3 u-mb-3"><p class="small u-m-0">Kolom: <code>nama | jumlah | satuan | harga | total</code> (boleh tambah <code>kategori | tanggal</code>). Minta AI kamu mengubah foto struk ke format ini, lalu tempel di atas.</p>
          <pre class="code-block">| nama | jumlah | satuan | harga | total |\n| Telur | 2 | kg | 28000 | 56000 |\n| DISKON | | | | -2000 |\n| TOTAL | | | | 54000 |</pre>
          <button type="button" class="btn btn-secondary btn-sm" data-action="copy-prompt">${I('copy')}Salin prompt untuk AI</button></div></details>
      ${sh.formErr ? `<div class="notice notice-danger">${I('alert')}<span>${sh.formErr}</span></div>` : ''}
      <div class="sheet-foot"><div class="xs muted">Teks dibaca di server; belum ada yang disimpan.</div>
        <button type="button" class="btn btn-primary" data-action="parse">Baca</button></div></div>`;
  }
  function modeSwitch(sh) {
    if (sh.editingId) return '';
    const m = sh.mode || 'form';
    return `<div class="seg seg-block" role="group" aria-label="Cara mencatat">
      <button type="button" data-action="mode" data-v="form" aria-pressed="${m === 'form'}">Formulir</button>
      <button type="button" data-action="mode" data-v="text" aria-pressed="${m === 'text'}">Tulis atau tempel</button></div>`;
  }

  // ── S-16 Telegram card ─────────────────────────────────────────────
  function telegramCard() {
    const tg = P.st.tg;
    if (!tg || tg.state === 'unavailable') return '';
    const head = `<div class="card-head"><h2>Telegram</h2>${tg.state === 'linked' ? '<span class="badge badge-ok">Terhubung</span>' : ''}</div>`;
    if (tg.state === 'none') return `<section class="card stack-md">${head}<p class="small u-m-0">Catat pengeluaran lewat chat, misalnya <code>teh 10k</code>, dan tanya sisa anggaran kapan saja.</p>
      <button class="btn btn-primary" data-action="tg-link">${I('link')}Hubungkan Telegram</button>${tg.err ? `<span class="error-text">${tg.err}</span>` : ''}</section>`;
    if (tg.state === 'code') return `<section class="card stack-md">${head}
      <div class="tg-code"><div class="qr-placeholder" role="img" aria-label="Kode QR tautan Telegram">${I('link')}<span class="xs">QR</span></div>
        <div class="stack u-gap-2"><p class="small u-m-0">Buka tautan ini di ponsel yang ada Telegram-nya, lalu tekan <strong>Start</strong>. Dari laptop, pindai QR dengan kamera ponsel.</p>
          <a class="btn btn-primary" href="#/bot" data-action="tg-open">${I('next')}Buka Telegram</a>
          <span class="help">Berlaku 10 menit · sisa <span class="num">9:41</span></span></div></div>
      <button class="btn btn-ghost" data-action="tg-link">Buat kode baru</button></section>`;
    return `<section class="card stack-md">${head}
      <div class="kv"><span class="muted">Akun</span><strong>@${esc(tg.username)}</strong></div>
      <div class="kv"><span class="muted">Terhubung sejak</span><span>${P.fmtDate(tg.since)}</span></div>
      <div class="field"><span class="label">Rekap mingguan</span><div class="seg" role="group" aria-label="Rekap mingguan">
        <button type="button" data-action="tg-recap" data-v="on" aria-pressed="${tg.recap}">Nyala</button><button type="button" data-action="tg-recap" data-v="off" aria-pressed="${!tg.recap}">Mati</button></div>
        <span class="help">Setiap Senin pukul 07.00: pengeluaran minggu lalu dibanding target.</span></div>
      <div class="row u-gap-2"><a class="btn btn-secondary" href="#/bot">${I('next')}Lihat chat</a><button class="btn btn-ghost btn-ghost-danger" data-action="tg-unlink">Putuskan</button></div></section>`;
  }

  // ── S-19 Impor ─────────────────────────────────────────────────────
  const COL_LABEL = { name: 'Nama barang', quantity: 'Jumlah', unit: 'Satuan', unit_price: 'Harga satuan', line_total: 'Total', category: 'Kategori', date: 'Tanggal', description: 'Keterangan', store: 'Toko', receipt: 'No. nota', skip: 'Abaikan' };
  function stepper(step) {
    return `<ol class="stepper">${['Sumber', 'Kolom', 'Periksa'].map((l, i) => `<li ${i + 1 === step ? 'aria-current="step"' : ''} class="${i + 1 < step ? 'done' : ''}"><span class="num">${i + 1}</span>${l}</li>`).join('')}</ol>`;
  }
  S.importPage = () => {
    const im = P.st.imp;
    let body = stepper(im.step);
    if (im.step === 1) {
      body += `<section class="card stack-md"><div class="field"><label for="im-file">Pilih file</label><input class="input" type="file" id="im-file" accept=".csv,.xlsx,text/csv" data-action="im-file"><span class="help">CSV atau XLSX, maks. 1 MB dan 1.000 baris.</span></div>
        <div class="field"><label for="im-text">Atau tempel dari spreadsheet</label><textarea class="textarea textarea-entry" id="im-text" data-ibind="text" placeholder="Salin sel dari Excel atau Google Sheets, lalu tempel di sini">${esc(im.text)}</textarea></div>
        <div class="field"><label for="im-date">Tanggal untuk baris tanpa tanggal</label><input class="input" type="date" id="im-date" data-ibind="defaultDate" max="${P.today()}" value="${im.defaultDate}"></div>
        ${im.err ? `<div class="notice notice-danger">${I('alert')}<span>${im.err}</span></div>` : ''}
        <div class="row between"><button class="btn btn-ghost" data-action="im-sample">Pakai contoh</button><button class="btn btn-primary" data-action="im-next">Lanjut</button></div></section>`;
    } else if (im.step === 2) {
      const rows = im.cols.map((c, i) => `<tr><td><strong>${esc(c.header || 'Kolom ' + String.fromCharCode(65 + i))}</strong><div class="xs muted">${c.samples.map(esc).join(' · ')}</div></td>
        <td><select class="select" aria-label="Isi kolom ${esc(c.header || i + 1)}" data-action="im-map" data-i="${i}">${Object.entries(COL_LABEL).map(([k, l]) => `<option value="${k}" ${im.mapping[i] === k ? 'selected' : ''}>${l}</option>`).join('')}</select></td></tr>`).join('');
      body += `<section class="card stack-md"><p class="small u-m-0">Cocokkan setiap kolom. Wajib: <strong>Nama barang</strong> dan salah satu <strong>Harga satuan</strong> atau <strong>Total</strong>.</p>
        <div class="table-wrap"><table class="data"><thead><tr><th>Kolom di file</th><th>Isinya</th></tr></thead><tbody>${rows}</tbody></table></div>
        ${im.err ? `<div class="notice notice-danger">${I('alert')}<span>${im.err}</span></div>` : ''}
        <div class="row between"><button class="btn btn-ghost" data-action="im-back">Kembali</button><button class="btn btn-primary" data-action="im-check">Periksa</button></div></section>`;
    } else {
      const pv = P.importPreview();
      const live = pv.groups.flatMap((g) => g.rows).filter((r) => !r.skip);
      const bad = live.filter((r) => r.issues.length).length;
      const total = pv.groups.reduce((a, g) => a + g.total, 0);
      const groups = pv.groups.map((g, gi) => `<section class="card import-group" aria-label="Grup ${P.fmtDate(g.date)}${g.store ? ' · ' + esc(g.store) : ''}">
        <div class="card-head"><div><h2>${P.fmtDay(g.date)}${g.store ? ' · ' + esc(g.store) : ''}</h2><span class="xs muted">${esc(catName(g.category))} · ${g.rows.filter((r) => !r.skip).length} item</span></div><strong class="num">${rp(g.total)}</strong></div>
        <div class="list">${g.rows.map((r) => `<div class="list-row ${r.skip ? 'is-skipped' : ''}"><span class="grow"><span class="title u-block">${esc(r.name || '(tanpa nama)')}</span>
          <span class="meta">${P.formatQty(r.qtyMilli)} ${esc(r.unit)}${r.basis === 'unit' && r.price != null ? ' × ' + rp(r.price) : ''}</span>
          ${r.issues.map((x) => `<span class="issue-inline">${I('alert', 'class="ic-sm"')}${esc(x)}</span>`).join('')}</span>
          <span class="amount">${r.subtotal != null ? rp(r.subtotal) : '—'}</span>
          <button class="btn btn-ghost btn-sm" data-action="im-skip" data-r="${r.idx}">${r.skip ? 'Pakai' : 'Lewati'}</button></div>`).join('')}</div>
        ${gi > 0 && pv.groups[gi - 1].date === g.date ? `<button class="btn btn-ghost btn-sm" data-action="im-merge" data-g="${g.key}">Gabung dengan atas</button>` : ''}
        ${g.merged ? `<button class="btn btn-ghost btn-sm" data-action="im-split" data-g="${g.key}">Pisahkan</button>` : ''}</section>`).join('');
      body += `${im.dupe ? `<div class="notice notice-warn">${I('alert')}<span>File ini sudah diimpor ${P.fmtDate(im.dupe.at)} (${im.dupe.rows} baris). Lanjutkan hanya kalau memang belum tercatat.</span></div>` : ''}
        <div class="filter-sum"><span>${live.length} baris → ${pv.groups.filter((g) => g.rows.some((r) => !r.skip)).length} transaksi${bad ? ` · <strong class="u-warning">${bad} baris perlu dicek</strong>` : ''}</span><strong class="num">${rp(total)}</strong></div>
        ${groups}
        <div class="card row between sticky-foot"><button class="btn btn-ghost" data-action="im-back">Kembali</button>
          <button class="btn btn-primary" data-action="im-save" ${bad ? 'disabled aria-describedby="im-bad"' : ''}>Simpan semua</button></div>
        ${bad ? '<span class="help" id="im-bad">Perbaiki atau lewati baris yang perlu dicek dulu.</span>' : ''}`;
    }
    return P.shell('transactions', 'Impor', body, { back: '#/transactions' });
  };

  // ── S-20 Bot (message catalogue as a chat preview) ─────────────────
  S.bot = () => {
    const msgs = P.st.chat.map((m, k) => `<div class="bubble ${m.from === 'me' ? 'bubble-me' : 'bubble-bot'}">${m.html}
      ${m.buttons && m.buttons.length ? `<div class="bubble-actions">${m.buttons.map((b) => `<button class="btn btn-secondary btn-sm" data-action="bot-btn" data-k="${k}" data-b="${esc(b.id)}" ${m.done ? 'disabled' : ''}>${esc(b.label)}</button>`).join('')}</div>` : ''}</div>`).join('');
    const ex = ['teh 10k', 'teh 10k, gula 15k', 'teh 10', 'kopi 18k #b', 'sisa minggu ini', 'hari ini habis berapa', 'harga 12k', 'batal'];
    const body = `<div class="notice notice-info">${I('info')}<span>Pratinjau balasan bot Telegram (S-20). Bukan layar aplikasi; data tercatat ke prototipe.</span></div>
      <section class="card chat" aria-label="Chat dengan Lumbung"><div class="chat-log" id="chat-log" aria-live="polite">${msgs || '<p class="small muted u-m-0">Kirim pesan seperti <code>teh 10k</code>.</p>'}</div>
        <form class="chat-input" data-action="bot-send"><label class="sr-only" for="bot-in">Pesan</label><input class="input" id="bot-in" autocomplete="off" placeholder="Tulis pesan…"><button class="btn btn-primary" type="submit">Kirim</button></form>
        <div class="pills" role="group" aria-label="Contoh pesan">${ex.map((x) => `<button class="pill" data-action="bot-example" data-v="${esc(x)}">${esc(x)}</button>`).join('')}</div></section>`;
    return P.shell('settings', 'Bot Telegram', body, { back: '#/settings/profile' });
  };

  // ── Price change (BR-031) ──────────────────────────────────────────
  const key = (s) => String(s || '').trim().toLowerCase().replace(/\s+/g, ' ');
  /** Previous purchase of the same item name + unit before (date, createdAt). */
  function previousPurchase(name, unit, date, createdAt) {
    let best = null;
    P.txs().forEach((t) => {
      if (t.date > date || (t.date === date && !(createdAt && t.createdAt < createdAt))) return;
      t.items.forEach((x) => {
        if (key(x.name) !== key(name) || key(x.unit) !== key(unit)) return;
        if (!best || t.date > best.date || (t.date === best.date && t.createdAt > best.createdAt)) best = { date: t.date, createdAt: t.createdAt, unitPrice: x.unitPrice };
      });
    });
    return best;
  }
  function priceChange(item, date, createdAt) {
    const prev = previousPurchase(item.name, item.unit, date, createdAt);
    if (!prev || item.unitPrice == null || item.unitPrice === prev.unitPrice) return null;
    return { amount: item.unitPrice - prev.unitPrice, prev: prev.unitPrice, prevDate: prev.date, name: item.name };
  }
  /** Compact amount: 500, 2k, 1,5k, 1,2jt (integer math, display only). */
  function compact(n) {
    if (n < 1000) return String(n);
    if (n < 1000000) { const t = Math.round(n / 100); return Math.floor(t / 10) + (t % 10 ? ',' + (t % 10) : '') + 'k'; }
    const t = Math.round(n / 100000); return Math.floor(t / 10) + (t % 10 ? ',' + (t % 10) : '') + 'jt';
  }
  const changeText = (c) => `${c.amount > 0 ? 'Naik' : 'Turun'} ${rp(Math.abs(c.amount))} dari ${rp(c.prev)} (${P.fmtDate(c.prevDate).replace(/ \d{4}$/, '')})`;
  /** PriceChangeBadge atom (UX spec MVP 2 §3.5). extra = number of other changed items. */
  function priceBadge(c, extra, tip) {
    if (!c) return '';
    const up = c.amount > 0;
    return `<span class="badge ${up ? 'badge-warn' : 'badge-ok'} price-badge" tabindex="0" data-tip="${esc(tip || changeText(c))}" aria-label="Harga ${up ? 'naik' : 'turun'} ${rp(Math.abs(c.amount))}: ${esc(tip || changeText(c))}">${up ? '↑' : '↓'}${compact(Math.abs(c.amount))}${extra ? ` <span class="muted">+${extra}</span>` : ''}</span>`;
  }
  function txChanges(t) { return t.items.map((it) => priceChange(it, t.date, t.createdAt)).filter(Boolean).sort((a, b) => Math.abs(b.amount) - Math.abs(a.amount)); }
  function txBadge(t) { const cs = txChanges(t); return cs.length ? priceBadge(cs[0], cs.length - 1, cs.map((c) => c.name + ': ' + changeText(c)).join(' · ')) : ''; }
  /** Month view (BR-031 rule 5): last price in month vs last price before it. */
  function monthChanges(period) {
    const first = P.periodFirst(period), last = P.periodLast(period), by = {};
    [...P.txs()].filter((t) => t.date >= first && t.date <= last).sort((a, b) => a.date.localeCompare(b.date) || a.createdAt.localeCompare(b.createdAt))
      .forEach((t) => t.items.forEach((x) => { const k = key(x.name) + '|' + key(x.unit); by[k] = Object.assign(by[k] || { first: x.unitPrice, firstDate: t.date }, { name: x.name, unit: x.unit, unitPrice: x.unitPrice }); }));
    return Object.values(by).map((x) => {
      const before = previousPurchase(x.name, x.unit, P.addDays(first, -1), null);
      const ref = before ? { price: before.unitPrice, date: before.date } : { price: x.first, date: x.firstDate };
      return ref.price !== x.unitPrice ? { name: x.name, unit: x.unit, prev: ref.price, now: x.unitPrice, amount: x.unitPrice - ref.price, prevDate: ref.date } : null;
    })
      .filter(Boolean).sort((a, b) => (b.amount > 0) - (a.amount > 0) || Math.abs(b.amount) - Math.abs(a.amount));
  }
  P.priceChange = priceChange; P.txChanges = txChanges;

  P.mvp2 = { priceBadge, txBadge, monthChanges, compact, changeText, issuesFor, sheetIssues, draftBanner, textPanel, modeSwitch, telegramCard, PROMPT, COL_LABEL };
})(window);
