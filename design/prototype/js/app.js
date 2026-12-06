/* Router, review toolbar, and interactions for the prototype. */
(function () {
  'use strict';
  const P = window.P, st = P.st, S = P.screens;
  const frame = document.getElementById('frame');
  let lastCategory = 'makan-minum';
  let toastTimer = null;

  // ── Routes ─────────────────────────────────────────────────────────
  const receiptTx = () => st.data.transactions.find((t) => t.date === '2026-11-24' && t.description === 'Belanja pasar') || st.data.transactions[0];
  const SCREENS = [
    ['S-01 Masuk', '#/login'], ['S-02 Daftar', '#/register'], ['S-03 Undangan', '#/invite'], ['S-04 Onboarding', '#/onboarding'],
    ['S-05 Ringkasan', '#/overview'], ['S-06 Form pengeluaran', '#/overview?quick'],
    ['S-08 Transaksi', '#/transactions'], ['S-09 Detail transaksi', () => '#/transactions/' + receiptTx().id],
    ['S-10 Anggaran', '#/budgets/2026-11'], ['S-11 Laporan mingguan', '#/reports/weekly'], ['S-12 Laporan bulanan', '#/reports/monthly/2026-11'],
    ['S-13 Anggota & undangan', '#/settings/members'], ['S-14 Kategori', '#/settings/categories'], ['S-15 Rumah tangga', '#/settings/household'],
    ['DS Design system', '#/design-system'], ['S-16 Profil', '#/settings/profile'], ['S-17 Lupa kata sandi', '#/forgot-password'], ['S-18 Atur ulang kata sandi', '#/reset-password'],
    ['S-06 Tulis atau tempel (MVP 2)', '#/overview?text'], ['S-19 Impor (MVP 2)', '#/transactions/import'], ['S-20 Bot Telegram (MVP 2)', '#/bot'],
    ['S-06 Pemasukan (MVP 3)', '#/overview?income'], ['S-21 Tren (MVP 3)', '#/reports/trends'], ['S-22 Periode anggaran (MVP 3)', '#/settings/household'],
    ['S-23 Dapur — Menu (MVP 3)', '#/kitchen/menu'], ['S-24 Dapur — Resep (MVP 3)', '#/kitchen/recipes'], ['S-25 Dapur — Belanja (MVP 3)', '#/kitchen/shopping'], ['S-26 Pengingat (MVP 3)', '#/settings/profile'],
  ];
  function route() {
    const h = location.hash || '#/overview';
    const [path, query] = h.slice(1).split('?');
    const seg = path.split('/').filter(Boolean);
    if (query === 'quick' && !st.sheet) openQuick();
    if (query === 'text' && !st.sheet) { openQuick(); st.sheet.mode = 'text'; }
    if (query === 'income' && !st.sheet) { openQuick(); st.sheet.type = 'income'; } // MVP 3 S-06 type switch
    switch (seg[0]) {
      case 'login': return S.login();
      case 'register': return S.register();
      case 'forgot-password': return S.forgot();
      case 'reset-password': return S.reset();
      case 'invite': return S.invite();
      case 'onboarding': return S.onboarding();
      case 'design-system': return S.designSystem();
      case 'bot': return S.bot();
      case 'transactions':
        if (seg[1] === 'import') return S.importPage();
        if (seg[1] === 'new') { history.replaceState(null, '', '#/transactions'); openQuick(); return S.transactions(); } // S-07 withdrawn: entry lives in the sheet
        if (seg[1]) return S.detail(seg[1]);
        return S.transactions();
      case 'budgets': return S.budget(seg[1] || P.periodOf(P.today()));
      case 'reports': return seg[1] === 'monthly' ? S.monthly(seg[2] || P.periodOf(P.today())) : seg[1] === 'trends' ? S.trends() : S.weekly();
      case 'kitchen': return S.kitchen(seg[1]);
      case 'settings':
        return { members: S.members, categories: S.categories, household: S.household, profile: S.profile }[seg[1]]?.() || S.settings();
      default: return S.overview();
    }
  }

  // ── Render with focus preservation ─────────────────────────────────
  function render() {
    const a = document.activeElement;
    const id = a && frame.contains(a) ? a.id : null;
    const sel = id && a.setSelectionRange && typeof a.selectionStart === 'number' ? [a.selectionStart, a.selectionEnd] : null;
    const scroll = frame.querySelector('#content')?.scrollTop || 0;
    const sheetScroll = frame.querySelector('.sheet')?.scrollTop || 0;
    frame.dataset.viewport = st.viewport;
    frame.dataset.theme = st.theme;
    const hadSheet = !!frame.querySelector('.sheet');
    frame.innerHTML = route() + P.sheet(st.sheet) + toastHtml();
    if (hadSheet) frame.querySelectorAll('.sheet').forEach((x) => (x.style.animation = 'none')); // animate only on open
    const c = frame.querySelector('#content'); if (c && keepScroll) c.scrollTop = scroll;
    const sh = frame.querySelector('.sheet'); if (sh && keepScroll) sh.scrollTop = sheetScroll;
    keepScroll = false;
    if (id) { const el = frame.querySelector('#' + CSS.escape(id)); if (el) { el.focus(); if (sel && el.setSelectionRange) try { el.setSelectionRange(...sel); } catch (e) { /* type=email */ } } }
    frame.querySelectorAll('[data-var]').forEach((el) => { el.textContent = getComputedStyle(el).getPropertyValue(el.dataset.var).trim(); });
    syncToolbar();
  }
  let keepScroll = false;
  function rerender() { keepScroll = true; render(); }
  function toastHtml() {
    if (!st.toast) return '';
    return `<div class="toast" role="status">${P.esc(st.toast.msg)}${st.toast.undo ? '<button data-action="undo">Batalkan</button>' : ''}</div>`;
  }
  function toast(msg, undo) {
    st.toast = { msg, undo }; clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { st.toast = null; rerender(); }, 5000);
    rerender();
  }

  // ── Review toolbar ─────────────────────────────────────────────────
  const tb = document.getElementById('review');
  tb.innerHTML = `<strong>Prototipe</strong>
    <label>Layar <select id="rv-screen">${SCREENS.map(([l], i) => `<option value="${i}">${l}</option>`).join('')}</select></label>
    <label>Ukuran <select id="rv-vp"><option value="mobile">Ponsel 390</option><option value="desktop">Desktop</option></select></label>
    <label>Tema <select id="rv-theme"><option value="light">Terang</option><option value="dark">Gelap</option></select></label>
    <label>Peran <select id="rv-role"><option value="owner">Pemilik (Ani)</option><option value="member">Anggota (Budi)</option></select></label>
    <label>Keadaan <select id="rv-state"><option value="normal">Normal</option><option value="no-budget">Tanpa anggaran</option><option value="empty">Kosong</option><option value="loading">Memuat</option><option value="error">Galat / tautan tidak berlaku</option><option value="waking">Server bangun</option></select></label>
    <button id="rv-reset" style="background:#2C2C29;color:#F7F7F5;border:1px solid #5C5C56;border-radius:6px;padding:3px 8px;cursor:pointer">Reset data</button>
    <span class="hint">Hari ini: ${P.fmtDay(P.today())} 2026 (tetap)</span>`;
  function syncToolbar() {
    const h = location.hash || '#/overview';
    const idx = SCREENS.findIndex(([, t]) => { const v = typeof t === 'function' ? t() : t; return v === h || (v.split('/').length > 2 && h.startsWith(v)); });
    if (idx >= 0) document.getElementById('rv-screen').value = String(idx);
    document.getElementById('rv-vp').value = st.viewport;
    document.getElementById('rv-theme').value = st.theme;
    document.getElementById('rv-role').value = st.role;
    document.getElementById('rv-state').value = st.state;
  }
  tb.addEventListener('change', (e) => {
    const t = e.target;
    if (t.id === 'rv-screen') { st.sheet = null; const target = SCREENS[t.value][1]; location.hash = typeof target === 'function' ? target() : target; return; }
    if (t.id === 'rv-vp') st.viewport = t.value;
    if (t.id === 'rv-theme') st.theme = t.value;
    if (t.id === 'rv-role') st.role = t.value;
    if (t.id === 'rv-state') st.state = t.value;
    render();
  });
  document.getElementById('rv-reset').addEventListener('click', () => {
    st.data = P.seed(); st.sheet = null; st.invitationUrl = null; st.forgotSent = false; render();
  });

  // ── Helpers ────────────────────────────────────────────────────────
  let idSeq = 1000;
  const newItem = () => ({ name: '', price: '', qty: '1', unit: 'pcs', basis: 'total', open: false });
  /** S-06: one sheet for quick and detailed entry (details and extra items optional). */
  function openQuick(prefill) {
    st.sheet = Object.assign({ kind: 'entry', editingId: null, date: P.today(), category: lastCategory, description: '', notes: '',
      showMore: false, err: false, formErr: null, items: [newItem()], mode: prefill ? 'form' : (st.entryMode || 'form'), text: '', issues: [], warnings: [], draft: false }, prefill || {});
  }
  function buildItems(items) {
    return items.map((it, i) => {
      const q = P.parseQty(it.qty), p = P.parseIDR(it.price);
      const { unitPrice, subtotal } = P.computeItem(q, it.basis, p);
      return { position: i + 1, name: it.name.trim(), qtyMilli: q, unit: it.unit.trim() || 'pcs', basis: it.basis, unitPrice, subtotal };
    });
  }
  function addTx(t) { P.mutate(() => st.data.transactions.push(t), { dates: [t.date] }); }
  function removeTx(id) {
    const t = st.data.transactions.find((x) => x.id === id);
    P.mutate(() => { st.data.transactions = st.data.transactions.filter((x) => x.id !== id); }, { dates: [t.date] });
    return t;
  }

  // ── Events ─────────────────────────────────────────────────────────
  frame.addEventListener('click', (e) => {
    const el = e.target.closest('[data-action]');
    if (!el || el.tagName === 'FORM') return;
    const a = el.dataset.action, id = el.dataset.id;
    if (a === 'close-sheet-bg') { if (e.target === el) { st.sheet = null; rerender(); } return; }
    switch (a) {
      case 'quick': e.preventDefault(); openQuick(); rerender(); break;
      case 'close-sheet': st.sheet = null; if (/\?(quick|text)/.test(location.hash)) history.replaceState(null, '', location.hash.split('?')[0]); rerender(); break;
      case 'add-item': st.sheet.items.push(newItem()); rerender(); setTimeout(() => frame.querySelector(`#e-n-${st.sheet.items.length - 1}`)?.focus()); break;
      case 'rm-item': st.sheet.items.splice(Number(el.dataset.i), 1); rerender(); break;
      case 'basis': st.sheet.items[Number(el.dataset.i)].basis = el.dataset.v; rerender(); break;
      case 'sug-name': {
        const it = st.sheet.items[Number(el.dataset.i)]; it.name = el.dataset.v;
        const c = P.categoryFor(it.name); if (c && Number(el.dataset.i) === 0 && !P.cat(c).archived) st.sheet.category = c;
        rerender(); frame.querySelector(`#e-p-${el.dataset.i}`)?.focus(); break;
      }
      case 'sug-price': st.sheet.items[Number(el.dataset.i)].price = el.dataset.v; rerender(); break;
      case 'edit-tx': {
        const t = st.data.transactions.find((x) => x.id === id);
        openQuick({ editingId: t.id, date: t.date, category: t.categoryId, description: t.description || '', notes: t.notes || '', showMore: !!(t.description || t.notes),
          items: t.items.map((it) => ({ name: it.name, qty: P.formatQty(it.qtyMilli), unit: it.unit, basis: it.basis, price: String(it.basis === 'unit' ? it.unitPrice : it.subtotal), open: it.qtyMilli !== 1000 || it.basis === 'unit' })) });
        rerender(); break;
      }
      case 'ask-delete': st.sheet = { kind: 'confirm', title: 'Hapus transaksi?', text: 'Transaksi ini tidak lagi dihitung di ringkasan dan laporan.', label: 'Hapus', danger: true, confirm: 'delete-tx', id }; rerender(); break;
      case 'delete-tx': {
        const t = removeTx(id); st.sheet = null; location.hash = '#/transactions';
        toast('Transaksi dihapus', () => addTx(t)); break;
      }
      case 'undo': { const u = st.toast && st.toast.undo; st.toast = null; if (u) u(); rerender(); break; }
      case 'budget-edit': st.sheet = { kind: 'budget', period: el.dataset.period, amount: el.dataset.prefill || '', reason: '' }; rerender(); break;
      case 'retry': st.state = 'normal'; render(); break;
      case 'clear-filters': st.filters = { q: '', category: '', range: 'all', from: '', to: '' }; rerender(); break;
      case 'member-menu': {
        const m = st.data.members.find((x) => x.id === id); const u = P.user(m.userId);
        st.sheet = { kind: 'confirm', title: 'Kelola ' + u.name, text: m.role === 'owner' ? 'Saat ini pemilik.' : 'Saat ini anggota. Anggota yang dikeluarkan langsung kehilangan akses; transaksinya tetap tersimpan.',
          label: 'Keluarkan', danger: true, confirm: 'remove-member', id, alt: m.role === 'owner' ? { label: 'Jadikan anggota', confirm: 'demote' } : { label: 'Jadikan pemilik', confirm: 'promote' } };
        rerender(); break;
      }
      case 'promote': st.data.members.find((x) => x.id === id).role = 'owner'; st.sheet = null; toast('Sekarang ada 2 pemilik'); break;
      case 'demote': st.data.members.find((x) => x.id === id).role = 'member'; st.sheet = null; toast('Peran diubah menjadi anggota'); break;
      case 'remove-member': st.data.members = st.data.members.filter((x) => x.id !== id); st.sheet = null; toast('Anggota dikeluarkan'); break;
      case 'make-link': {
        st.invitationUrl = 'https://lumbung.vercel.app/invite#t=' + Math.random().toString(36).slice(2, 12) + Math.random().toString(36).slice(2, 12);
        st.data.invitations.unshift({ id: 'i' + idSeq++, kind: 'link', email: null, status: 'pending', expiresAt: P.addDays(P.today(), 3), createdAt: P.today() });
        rerender(); break;
      }
      case 'copy-link': toast('Tautan disalin. Bagikan lewat WhatsApp atau chat lain.'); break;
      case 'resend': toast('Undangan dikirim ulang. Tautan lama tidak berlaku lagi.'); break;
      case 'revoke': st.data.invitations.find((x) => x.id === id).status = 'revoked'; toast('Undangan dicabut'); break;
      case 'cat-new': st.sheet = { kind: 'category', id: null, name: '' }; rerender(); break;
      case 'cat-edit': { const c = P.cat(id); st.sheet = { kind: 'category', id, name: c.name }; rerender(); break; }
      case 'cat-archive': { const c = P.cat(id); st.sheet = { kind: 'confirm', title: 'Arsipkan ' + c.name + '?', text: 'Kategori tidak bisa dipilih untuk transaksi baru, tapi tetap tampil di transaksi lama.', label: 'Arsipkan', confirm: 'archive-cat', id }; rerender(); break; }
      case 'archive-cat': P.cat(id).archived = true; st.sheet = null; toast('Kategori diarsipkan'); break;
      case 'unarchive': {
        const c = P.cat(id);
        if (st.data.categories.some((x) => !x.archived && x.name.toLowerCase() === c.name.toLowerCase())) { toast('Nama kategori sudah dipakai kategori aktif'); break; }
        c.archived = false; toast('Kategori dipulihkan'); break;
      }
      case 'leave': {
        const owners = st.data.members.filter((m) => m.role === 'owner');
        if (P.isOwner() && owners.length === 1) { toast('Kamu satu-satunya pemilik. Jadikan anggota lain pemilik dulu.'); break; }
        st.sheet = { kind: 'confirm', title: 'Keluar dari rumah tangga?', text: 'Kamu tidak bisa melihat data rumah tangga ini lagi kecuali diundang ulang.', label: 'Keluar', danger: true, confirm: 'left' }; rerender(); break;
      }
      case 'left': st.sheet = null; location.hash = '#/onboarding'; break;
      case 'joined': st.role = 'member'; break;
      case 'toast': toast(el.dataset.msg); break;
      case 'remove-photo': P.users[P.meId()].photo = null; toast('Foto dihapus. Inisial akan tampil.'); break;
    }
  });

  frame.addEventListener('input', (e) => {
    const t = e.target;
    if (t.dataset.bind && st.sheet) {
      st.sheet[t.dataset.bind] = t.value;
      if (t.dataset.bind === 'amount') {
        const v = P.parseIDR(t.value); const out = frame.querySelector('[data-out="amount"]');
        if (out) out.textContent = v !== null ? '= ' + P.formatIDR(v) : 'Boleh pakai k / rb / jt.';
        if (st.sheet.kind === 'budget') rerender();
      }
      return;
    }
    if (t.dataset.ei !== undefined && st.sheet) { st.sheet.items[Number(t.dataset.ei)][t.dataset.k] = t.value; rerender(); return; }
    if (t.dataset.sbind && st.sheet) { st.sheet[t.dataset.sbind] = t.value; return; }
    if (t.dataset.filter) { st.filters[t.dataset.filter] = t.value; if (t.type !== 'date') rerender(); }
  });
  frame.addEventListener('change', (e) => {
    const t = e.target;
    if (t.dataset.action === 'photo' && t.files && t.files[0]) { setPhoto(t.files[0]); return; }
    if (t.dataset.bind && st.sheet) st.sheet[t.dataset.bind] = t.value;
    if (t.dataset.sbind && st.sheet) { st.sheet[t.dataset.sbind] = t.value; if (t.dataset.sbind === 'category') lastCategory = t.value; }
    if (t.dataset.filter && t.type === 'date') { st.filters[t.dataset.filter] = t.value; rerender(); }
  });
  // <details> open state survives re-renders ('toggle' does not bubble, so capture it)
  frame.addEventListener('toggle', (e) => {
    const d = e.target; if (!st.sheet || st.sheet.kind !== 'entry' || !d.dataset) return;
    if (d.dataset.action === 'toggle-item') st.sheet.items[Number(d.dataset.i)].open = d.open;
    if (d.dataset.action === 'toggle-more') st.sheet.showMore = d.open;
  }, true);

  /** Client-side: validate, center-crop to square, resize to 256×256 WebP (SRS-PRF-002). */
  function setPhoto(file) {
    if (!/^image\/(jpeg|png|webp)$/.test(file.type)) { toast('Format harus JPG, PNG, atau WebP'); return; }
    if (file.size > 5 * 1024 * 1024) { toast('Ukuran foto maksimal 5 MB'); return; }
    const img = new Image();
    img.onload = () => {
      const side = Math.min(img.width, img.height), c = document.createElement('canvas');
      c.width = c.height = 256;
      c.getContext('2d').drawImage(img, (img.width - side) / 2, (img.height - side) / 2, side, side, 0, 0, 256, 256);
      P.users[P.meId()].photo = c.toDataURL('image/webp', 0.85);
      URL.revokeObjectURL(img.src); toast('Foto profil diperbarui');
    };
    img.onerror = () => toast('Foto tidak bisa dibaca');
    img.src = URL.createObjectURL(file);
  }
  frame.addEventListener('submit', (e) => {
    e.preventDefault();
    const f = e.target, a = f.dataset.action;
    if (a === 'login') { st.state = 'normal'; location.hash = '#/overview'; }
    if (a === 'register') location.hash = '#/onboarding';
    if (a === 'forgot') { st.forgotSent = true; render(); }
    if (a === 'reset') { location.hash = '#/login'; toast('Kata sandi diganti. Silakan masuk lagi.'); }
    if (a === 'create-household') location.hash = '#/overview';
    if (a === 'entry-save') {
      const sh = st.sheet;
      const filled = sh.items.filter((it, i) => i === 0 || it.name.trim() || it.price);
      const bad = filled.findIndex((it) => !it.name.trim() || P.parseIDR(it.price) === null || P.parseQty(it.qty || '1') === null);
      if (bad >= 0) { sh.err = true; sh.formErr = filled.length > 1 ? `Item ${bad + 1} belum lengkap: isi nama, harga, dan jumlah (maks. 3 desimal).` : null; rerender(); return; }
      if (!sh.date || sh.date > P.today()) { sh.formErr = 'Tanggal tidak boleh di masa depan.'; rerender(); return; }
      const items = buildItems(filled.map((it) => ({ ...it, qty: it.qty || '1', unit: it.unit || 'pcs' })));
      const data = { date: sh.date, categoryId: sh.category, description: sh.description.trim() || null, notes: sh.notes.trim() || null, items, total: items.reduce((x, it) => x + it.subtotal, 0) };
      lastCategory = sh.category; st.sheet = null;
      if (/\?(quick|text)/.test(location.hash)) history.replaceState(null, '', location.hash.split('?')[0]);
      if (sh.editingId) {
        const old = st.data.transactions.find((x) => x.id === sh.editingId);
        P.mutate(() => Object.assign(old, data, { version: old.version + 1 }), { dates: [old.date, data.date] });
        toast('Perubahan disimpan · ' + P.formatIDR(data.total));
      } else {
        const t = Object.assign({ id: 't' + idSeq++, createdBy: P.meId(), version: 1, createdAt: new Date().toISOString() }, data);
        addTx(t); toast('Tersimpan · ' + P.formatIDR(t.total), () => removeTx(t.id));
      }
    }
    if (a === 'budget-save') {
      const sh = st.sheet, amount = P.parseIDR(sh.amount);
      if (amount === null) { toast('Jumlah anggaran belum valid'); return; }
      const b = st.data.budgets.find((x) => x.period === sh.period);
      const cur = P.periodOf(P.today());
      if (!b) {
        st.data.budgets.push({ period: sh.period, amount, createdOn: P.today(), revisions: [{ n: 1, amount, reason: sh.reason || null, by: P.meId(), at: P.today() }] });
        st.sheet = null; toast('Anggaran ' + P.fmtPeriod(sh.period) + ' disimpan'); return;
      }
      if (b.amount === amount) { st.sheet = null; toast('Tidak ada perubahan'); return; }
      const apply = () => { b.amount = amount; b.revisions.push({ n: b.revisions.length + 1, amount, reason: sh.reason || null, by: P.meId(), at: P.today() }); };
      if (sh.period === cur) P.mutate(apply, { budgetChanged: true });
      else if (sh.period < cur) { const segs = P.budgetSegments(sh.period); apply(); b.snapshot = Object.fromEntries(segs.map((s) => [s.start, s.target])); }
      else apply();
      st.sheet = null; toast('Anggaran diubah · target minggu berikutnya dihitung ulang');
    }
    if (a === 'cat-save') {
      const sh = st.sheet, name = (sh.name || '').trim();
      if (!name) { sh.err = 'Isi nama kategori.'; rerender(); return; }
      if (st.data.categories.some((c) => !c.archived && c.id !== sh.id && c.name.toLowerCase() === name.toLowerCase())) { sh.err = 'Nama kategori sudah dipakai.'; rerender(); return; }
      if (sh.id) P.cat(sh.id).name = name;
      else st.data.categories.push({ id: 'c' + idSeq++, name, icon: 'tag', isDefault: false, color: 'lainnya' });
      st.sheet = null; toast('Kategori disimpan');
    }
    if (a === 'invite-email') {
      const input = f.querySelector('input'); const v = input.value.trim();
      if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v)) { input.setAttribute('aria-invalid', 'true'); input.focus(); return; }
      st.data.invitations.unshift({ id: 'i' + idSeq++, kind: 'email', email: v, status: 'pending', expiresAt: P.addDays(P.today(), 3), createdAt: P.today() });
      toast('Undangan dikirim ke ' + v);
    }
  });

  // Chart tooltips
  frame.addEventListener('mouseover', (e) => {
    const hit = e.target.closest('[data-tip]'); const chart = e.target.closest('[data-chart]');
    frame.querySelectorAll('.tooltip').forEach((x) => x.remove());
    if (!hit || !chart) return;
    const r = hit.getBoundingClientRect(), cr = chart.getBoundingClientRect();
    const tip = document.createElement('div'); tip.className = 'tooltip';
    tip.innerHTML = hit.dataset.tip.split('|').map((l, i) => (i ? P.esc(l) : '<strong>' + P.esc(l) + '</strong>')).join('<br>');
    tip.style.left = (r.left - cr.left + r.width / 2) + 'px'; tip.style.top = '8px';
    chart.appendChild(tip);
  });
  frame.addEventListener('mouseleave', () => frame.querySelectorAll('.tooltip').forEach((x) => x.remove()), true);
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && st.sheet) { st.sheet = null; rerender(); } });

  window.addEventListener('hashchange', () => render());
  window.addEventListener('p:render', () => rerender()); // MVP 2 scripts (app-mvp2.js)
  frame.addEventListener('click', (e) => { const j = e.target.closest('[data-jump]'); if (j) { e.preventDefault(); frame.querySelector('#' + j.dataset.jump)?.scrollIntoView({ behavior: 'smooth' }); } });
  fetch('../tokens/tokens.json').then((r) => r.json()).then((t) => { P.tokens = t; if (location.hash.startsWith('#/design-system')) render(); }).catch(() => {});
  render();
})();
