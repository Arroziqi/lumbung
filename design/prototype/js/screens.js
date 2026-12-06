/* Screen renderers S-01..S-18 (UX spec §3). Return HTML strings. */
(function (root) {
  'use strict';
  const P = root.P;
  const I = P.icon;
  const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const rp = (n) => '<span class="num">' + P.formatIDR(n) + '</span>';
  const BRAND = 'Lumbung'; // tokens.json meta.brand (OQ-05)

  // ── Shared pieces ──────────────────────────────────────────────────
  /** Avatar atom: photo when the user has one, otherwise initials (size: 'sm' | 'md' | 'lg'). */
  function avatar(u, size) {
    const cls = 'avatar' + (size && size !== 'md' ? ' avatar-' + size : '');
    const initials = u.name.split(' ').map((x) => x[0]).slice(0, 2).join('');
    return u.photo ? `<span class="${cls}"><img src="${esc(u.photo)}" alt=""></span>` : `<span class="${cls}" aria-hidden="true">${initials}</span>`;
  }
  const NAV = [
    ['overview', 'Ringkasan', 'home', '#/overview'],
    ['transactions', 'Transaksi', 'list', '#/transactions'],
    ['kitchen', 'Dapur', 'utensils', '#/kitchen/menu'], // MVP 3, OQ-29 (a)
    ['budgets', 'Anggaran', 'wallet', '#/budgets/2026-11'],
    ['reports', 'Laporan', 'chart', '#/reports/weekly'],
    ['settings', 'Pengaturan', 'settings', '#/settings'],
  ];
  function shell(active, title, body, opts = {}) {
    const me = P.user(P.meId());
    const side = NAV.map(([k, l, ic, href]) => `<a class="side-link" href="${href}" ${k === active ? 'aria-current="page"' : ''}>${I(ic)}<span>${l}</span></a>`).join('');
    // MVP 3 (OQ-29 (a)): five destinations in the bar, Pengaturan from the avatar; "+ Catat" floats above the bar (MVP 1.1)
    const bottom = NAV.filter((n) => n[0] !== 'settings').map(([k, l, ic, href]) =>
      `<a class="nav-item" href="${href}" ${k === active ? 'aria-current="page"' : ''}>${I(ic)}<span>${l}</span></a>`).join('');
    const lead = opts.back
      ? `<a class="icon-btn" href="${opts.back}" aria-label="Kembali">${I('back')}</a>`
      : `<a class="topbar-logo mobile-only" href="#/overview" aria-label="${BRAND} — Ringkasan">${P.logoMark(32)}</a>`;
    const role = P.isOwner() ? 'Pemilik' : 'Anggota';
    const meLink = `<a class="topbar-avatar" href="#/settings" title="${esc(me.name)} · ${role}" aria-label="Pengaturan dan profil ${esc(me.name)}">${avatar(me)}</a>`;
    return `<div class="app">
      <nav class="sidebar" aria-label="Navigasi utama">
        <a class="brand" href="#/overview">${P.logoMark(36)}<span>${BRAND}</span></a>
        <div class="hh">${I('home')}<span>${esc(P.st.data.household.name)}</span></div>
        <button class="btn btn-primary" data-action="quick">${I('plus')}Catat</button>
        ${side}
        <div class="spacer"></div>
        <a class="me" href="#/settings/profile">${avatar(me)}<span class="grow"><span class="t-label u-block">${esc(me.name)}</span><span class="t-caption muted">${role}</span></span></a>
      </nav>
      <div class="main">
        <header class="topbar">${lead}<div class="topbar-title"><h1>${title}</h1>${opts.sub ? `<span class="sub">${opts.sub}</span>` : ''}</div>${opts.actions || ''}
          ${meLink}</header>
        <main class="content" id="content"><div class="content-inner">${stateGate(body)}</div></main>
      </div>
      <button class="nav-fab nav-fab-float" data-action="quick" aria-label="Catat pengeluaran">${I('plus')}</button>
      <nav class="bottom-nav" aria-label="Navigasi utama">${bottom}</nav>
    </div>`;
  }
  function stateGate(body) {
    const s = P.st.state;
    if (s === 'loading') return skeleton();
    if (s === 'error') return `<div class="card"><div class="notice notice-danger">${I('alert')}<div><strong>Gagal memuat data.</strong><br>Periksa koneksi lalu coba lagi.</div></div><div class="u-mt-3"><button class="btn btn-secondary" data-action="retry">${I('refresh')}Coba lagi</button></div></div>`;
    if (s === 'waking') return `<div class="card"><div class="notice notice-info">${I('server')}<div><strong>Menyiapkan server…</strong><br>Biasanya kurang dari satu menit. Data kamu aman.</div></div><div class="progress u-mt-3"><span style="width:35%"></span></div></div>` + skeleton();
    return body;
  }
  function skeleton() {
    const card = (h) => `<div class="card"><div class="skel skel-line"></div><div class="skel skel-block" style="height:${h}px"></div></div>`;
    return card(64) + card(40) + card(120);
  }
  function catIcon(c, size) {
    return `<span class="cat-icon" style="background:${P.catColor(c)}${size ? `;width:${size}px;height:${size}px` : ''}">${I(c.icon)}</span>`;
  }
  function txRow(t) {
    const c = P.cat(t.categoryId);
    const by = P.user(t.createdBy).name.split(' ')[0];
    return `<a class="list-row" href="#/transactions/${t.id}">${catIcon(c)}
      <span class="grow"><span class="title u-block">${esc(P.txTitle(t))}</span>
      <span class="meta">${esc(c.name)} · ${t.items.length > 1 ? t.items.length + ' item · ' : ''}${by}</span></span>
      ${P.mvp2 ? P.mvp2.txBadge(t) : ''}<span class="amount">${P.formatIDR(t.total)}</span></a>`;
  }
  function statusBadge(status) {
    return { closed: '<span class="badge">Selesai</span>', current: '<span class="badge badge-ok">Berjalan</span>', planned: '<span class="badge badge-info">Akan datang</span>' }[status];
  }
  function empty(icon, title, text, action) {
    return `<div class="empty">${I(icon)}<h3>${title}</h3><p>${text}</p>${action || ''}</div>`;
  }

  // ── Cards ──────────────────────────────────────────────────────────
  function weekCard(w) {
    const title = `Minggu ini <span class="muted small">(${P.fmtRange(w.weekStart, w.weekEnd)})</span>`;
    if (w.target === null && !w.segments.some((s) => s.target !== null)) {
      return `<section class="card" aria-labelledby="wk"><div class="card-head"><h2 id="wk">${title}</h2></div>
        <div class="hero-label">Pengeluaran minggu ini</div><div class="hero">${rp(w.actual)}</div>
        <div class="notice notice-info u-mt-3">${I('info')}<span>Belum ada target karena anggaran bulan ini belum diatur.</span></div></section>`;
    }
    const pct = Math.min(100, Math.round((w.actual / Math.max(w.target, 1)) * 100));
    const head = w.over
      ? `<div class="hero-label">Melebihi target</div><div class="hero u-warning">${rp(w.actual - w.target)}</div>`
      : `<div class="hero-label">Sisa target</div><div class="hero">${rp(w.remaining)}</div>`;
    return `<section class="card" aria-labelledby="wk">
      <div class="card-head"><h2 id="wk">${title}</h2>${w.over ? `<span class="badge badge-warn">${I('alert')}Di atas target</span>` : `<span class="badge badge-ok">${I('check')}Sesuai rencana</span>`}</div>
      ${head}
      <div class="progress ${w.over ? 'warn' : ''} u-mt-3" role="progressbar" aria-valuenow="${pct}" aria-valuemin="0" aria-valuemax="100" aria-label="Realisasi terhadap target"><span style="width:${pct}%"></span></div>
      <div class="week-figures"><div><span>Realisasi</span><strong>${rp(w.actual)}</strong></div><div class="u-text-right"><span>Target</span><strong>${rp(w.target)}</strong></div></div>
      ${w.untracked ? `<p class="xs muted u-mt-2">Sebagian minggu ini jatuh di bulan yang belum punya anggaran, jadi targetnya hanya untuk hari yang sudah dianggarkan.</p>` : ''}
    </section>`;
  }
  function changeLine(ch) {
    if (ch.percent === null) return `<span class="muted small">— (minggu lalu kosong)</span>`;
    const up = ch.amount > 0;
    return `<span class="change ${up ? 'up' : 'down'}">${I(up ? 'up' : 'down')}${P.formatIDR(Math.abs(ch.amount))} (${up ? '+' : '−'}${Math.abs(ch.percent).toLocaleString('id-ID')}%)</span>
      <span class="xs muted">${up ? 'lebih banyak' : 'lebih sedikit'} dari minggu lalu</span>`;
  }
  function hbars(rows) {
    if (!rows.length) return `<p class="muted small">Belum ada pengeluaran.</p>`;
    const max = rows[0].amount;
    return `<div class="hbar">${rows.map((r) => `<div class="hbar-row">
      <span class="lbl"><span class="dot" style="background:${P.catColor(r.category)}"></span><span>${esc(r.category.name)}</span></span>
      <span class="num">${P.formatIDR(r.amount)} <span class="muted xs">${r.percent.toLocaleString('id-ID')}%</span></span>
      <span class="track"><span style="width:${Math.max(2, (r.amount / max) * 100)}%"></span></span></div>`).join('')}</div>`;
  }
  /** Weekly bars: actual (one series) + target tick. Over-target bars use the warning mark with a text badge in the table. */
  function weeklyChart(ws) {
    const W = 640, H = 220, pad = { l: 52, r: 8, t: 8, b: 28 };
    const max = Math.max(...ws.map((w) => Math.max(w.actual, w.target || 0)), 1);
    const nice = Math.ceil(max / 200000) * 200000;
    const iw = W - pad.l - pad.r, ih = H - pad.t - pad.b;
    const bw = Math.min(36, (iw / ws.length) * 0.5);
    const y = (v) => pad.t + ih - (v / nice) * ih;
    const ticks = [0, nice / 2, nice];
    let g = ticks.map((t) => `<g class="grid"><line x1="${pad.l}" x2="${W - pad.r}" y1="${y(t)}" y2="${y(t)}"/></g><g class="axis"><text x="${pad.l - 8}" y="${y(t) + 4}" text-anchor="end">${P.formatCompact(t)}</text></g>`).join('');
    ws.forEach((w, i) => {
      const cx = pad.l + (iw / ws.length) * (i + 0.5);
      const h = Math.max(0, ih - (y(w.actual) - pad.t));
      const tip = `${P.fmtRange(w.weekStart, w.weekEnd)}|Realisasi ${P.formatIDR(w.actual)}|Target ${P.formatIDR(w.target)}${w.over ? '|Di atas target' : ''}`;
      g += `<rect class="hit" x="${cx - (iw / ws.length) / 2}" y="${pad.t}" width="${iw / ws.length}" height="${ih}" data-tip="${esc(tip)}"/>`;
      if (h > 0) g += `<path class="bar ${w.over ? 'over' : ''}" d="M${cx - bw / 2},${y(0)} V${y(w.actual) + 4} q0,-4 4,-4 h${bw - 8} q4,0 4,4 V${y(0)} Z"/>`;
      if (w.target !== null) g += `<line class="target" x1="${cx - bw / 2 - 6}" x2="${cx + bw / 2 + 6}" y1="${y(w.target)}" y2="${y(w.target)}"/>`;
      g += `<g class="axis"><text x="${cx}" y="${H - 8}" text-anchor="middle">${P.fmtRange(w.weekStart, w.weekEnd).replace(/ [A-Z][a-z]+$/, '')}</text></g>`;
    });
    return `<div class="legend"><span><i class="sw"></i>Realisasi</span><span><i class="sw over"></i>Realisasi di atas target</span><span><i class="sw tgt"></i>Target</span></div>
      <div class="chart" data-chart><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Grafik realisasi dan target per minggu; detail ada di tabel di bawah">${g}</svg></div>`;
  }

  // ── S-01..S-04, S-17, S-18: public screens ─────────────────────────
  function authFrame(inner) {
    return `<div class="auth"><div class="auth-card"><div class="auth-brand">${P.logoMark(40)}<span>${BRAND}</span></div>${inner}</div></div>`;
  }
  const S = {};
  S.login = () => authFrame(`<div><h1>Masuk</h1><p class="lead">Catat dan pantau pengeluaran rumah tangga.</p></div>
    ${P.st.state === 'error' ? `<div class="notice notice-danger">${I('alert')}<span>Email atau kata sandi salah.</span></div>` : ''}
    <form class="form" data-action="login">
      <div class="field"><label for="em">Email</label><input class="input" id="em" type="email" autocomplete="email" value="ani@mail.com"></div>
      <div class="field"><div class="row between"><label for="pw">Kata sandi</label><a class="link" href="#/forgot-password">Lupa kata sandi?</a></div><input class="input" id="pw" type="password" autocomplete="current-password" value="rahasia123"></div>
      <button class="btn btn-primary btn-block" type="submit">Masuk</button>
    </form><p class="small muted u-m-0 u-text-center">Belum punya akun? <a class="link" href="#/register">Daftar</a></p>`);
  S.register = () => authFrame(`<div><h1>Buat akun</h1><p class="lead">Gratis. Setelah daftar, buat rumah tangga atau gabung lewat undangan.</p></div>
    <form class="form" data-action="register">
      <div class="field"><label for="nm">Nama lengkap</label><input class="input" id="nm" autocomplete="name" placeholder="Ani Lestari"></div>
      <div class="field"><label for="em2">Email</label><input class="input" id="em2" type="email" autocomplete="email" placeholder="nama@email.com"></div>
      <div class="field"><label for="pw2">Kata sandi</label><input class="input" id="pw2" type="password" autocomplete="new-password" aria-describedby="pwh"><span class="help" id="pwh">Minimal 8 karakter.</span></div>
      <button class="btn btn-primary btn-block" type="submit">Daftar</button>
    </form><p class="small muted u-m-0 u-text-center">Sudah punya akun? <a class="link" href="#/login">Masuk</a></p>`);
  S.forgot = () => authFrame(P.st.forgotSent
    ? `<div><h1>Cek email kamu</h1><p class="lead">Jika email terdaftar, tautan untuk mengatur ulang kata sandi sudah dikirim. Tautan berlaku 60 menit.</p></div>
       <a class="btn btn-secondary btn-block" href="#/login">Kembali ke Masuk</a>`
    : `<div><h1>Lupa kata sandi</h1><p class="lead">Masukkan email akunmu. Kami kirim tautan untuk membuat kata sandi baru.</p></div>
       <form class="form" data-action="forgot"><div class="field"><label for="em3">Email</label><input class="input" id="em3" type="email" autocomplete="email" required></div>
       <button class="btn btn-primary btn-block" type="submit">Kirim tautan</button></form>
       <a class="link u-text-center" href="#/login">Kembali ke Masuk</a>`);
  S.reset = () => authFrame(P.st.state === 'error'
    ? `<div><h1>Tautan tidak berlaku</h1><p class="lead">Tautan sudah dipakai, kedaluwarsa, atau ada permintaan yang lebih baru.</p></div>
       <a class="btn btn-primary btn-block" href="#/forgot-password">Kirim ulang tautan</a>`
    : `<div><h1>Buat kata sandi baru</h1><p class="lead">Setelah ini, semua perangkat lain akan keluar otomatis.</p></div>
       <form class="form" data-action="reset">
       <div class="field"><label for="np">Kata sandi baru</label><input class="input" id="np" type="password" autocomplete="new-password" aria-describedby="nph"><span class="help" id="nph">Minimal 8 karakter.</span></div>
       <div class="field"><label for="np2">Ulangi kata sandi</label><input class="input" id="np2" type="password" autocomplete="new-password"></div>
       <button class="btn btn-primary btn-block" type="submit">Simpan kata sandi</button></form>`);
  S.invite = () => authFrame(P.st.state === 'error'
    ? `<div><h1>Undangan tidak berlaku</h1><p class="lead">Undangan sudah dipakai, dicabut, atau kedaluwarsa. Minta tautan baru ke pemilik rumah tangga.</p></div><a class="btn btn-secondary btn-block" href="#/login">Ke halaman Masuk</a>`
    : `<div class="card u-text-center"><div class="row u-mb-3 invite-logo">${P.logoMark(48)}</div>
       <p class="muted small u-m-0">Ani Lestari mengundangmu bergabung ke</p><h1 class="u-mt-1 u-mb-2">Keluarga Ani</h1>
       <p class="xs muted u-m-0">Berlaku sampai 27 Nov 2026 · Peran: Anggota</p></div>
       <a class="btn btn-primary btn-block" href="#/overview" data-action="joined">Gabung sebagai Budi</a>
       <p class="small muted u-text-center u-m-0">Bukan Budi? <a class="link" href="#/login">Masuk dengan akun lain</a> · <a class="link" href="#/register">Daftar</a></p>`);
  S.onboarding = () => authFrame(`<div><h1>Halo, Ani 👋</h1><p class="lead">Mulai dengan membuat rumah tangga, atau gabung ke yang sudah ada.</p></div>
    <form class="card form" data-action="create-household"><h2 class="u-m-0 card-title-strong">Buat rumah tangga</h2>
      <div class="field"><label for="hn">Nama rumah tangga</label><input class="input" id="hn" value="Keluarga Ani"></div>
      <div class="field"><label for="tz">Zona waktu</label><select class="select" id="tz"><option>Asia/Jakarta (WIB)</option><option>Asia/Makassar (WITA)</option><option>Asia/Jayapura (WIT)</option></select></div>
      <p class="help u-m-0">Kami buatkan 9 kategori bawaan. Bisa diubah nanti.</p>
      <button class="btn btn-primary btn-block" type="submit">Buat rumah tangga</button></form>
    <div class="card form"><h2 class="u-m-0 card-title-strong">Punya undangan?</h2>
      <div class="field"><label for="il">Tempel tautan undangan</label><input class="input" id="il" placeholder="https://…/invite#t=…"></div>
      <a class="btn btn-secondary btn-block" href="#/invite">Buka undangan</a></div>`);

  // ── S-05 Ringkasan ──────────────────────────────────────────────────
  /** One insight chart: cumulative spending vs even budget pace (SRS-RPT-008). */
  function paceChart(p) {
    const W = 360, H = 170, pad = { l: 4, r: 14, t: 24, b: 20 };
    const n = p.daysInMonth;
    const top = Math.max(p.budget || 0, p.actual || 0, 1);
    const iw = W - pad.l - pad.r, ih = H - pad.t - pad.b;
    const x = (day) => pad.l + ((day - 1) / (n - 1)) * iw;
    const y = (v) => pad.t + ih - (v / (top * 1.08)) * ih;
    const pts = (key) => p.days.filter((d) => d[key] !== null).map((d) => `${x(d.day).toFixed(1)},${y(d[key]).toFixed(1)}`).join(' ');
    const last = p.days.find((d) => d.date === p.asOf);
    let g = `<g class="grid"><line x1="${pad.l}" x2="${W - pad.r}" y1="${y(0)}" y2="${y(0)}"/></g>`;
    if (p.budget !== null) {
      g += `<g class="grid"><line x1="${pad.l}" x2="${W - pad.r}" y1="${y(p.budget)}" y2="${y(p.budget)}"/></g>
        <g class="axis"><text x="${pad.l}" y="${y(p.budget) - 6}">Anggaran ${P.formatCompact(p.budget)}</text></g>
        <polyline class="pace" points="${pts('planned')}"/>`;
    }
    const area = `${x(1).toFixed(1)},${y(0)} ${pts('cumulative')} ${x(last.day).toFixed(1)},${y(0)}`;
    g += `<polygon class="area" points="${area}"/><polyline class="line" points="${pts('cumulative')}"/>
      <circle class="end" cx="${x(last.day)}" cy="${y(last.cumulative)}" r="5"/>
      <g class="axis"><text class="end-label" x="${x(last.day) - 8}" y="${y(last.cumulative) - 10}" text-anchor="end">${P.formatCompact(last.cumulative)}</text></g>`;
    [1, 8, 15, 22, n].forEach((d) => (g += `<g class="axis"><text x="${x(d)}" y="${H - 6}" text-anchor="middle">${d}</text></g>`));
    p.days.forEach((d) => {
      const tip = `${P.fmtDate(d.date)}|${d.cumulative === null ? 'Belum terjadi' : 'Realisasi ' + P.formatIDR(d.cumulative)}${d.planned !== null ? '|Rencana ' + P.formatIDR(d.planned) : ''}`;
      g += `<rect class="hit" x="${x(d.day) - iw / (n - 1) / 2}" y="${pad.t}" width="${iw / (n - 1)}" height="${ih}" data-tip="${esc(tip)}"/>`;
    });
    return `<div class="legend"><span><i class="sw"></i>Realisasi (kumulatif)</span>${p.budget !== null ? '<span><i class="sw pace"></i>Rencana merata</span>' : ''}</div>
      <div class="chart" data-chart><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Pengeluaran kumulatif bulan ini dibanding rencana merata. Angka ada di ringkasan di atas grafik.">${g}</svg></div>`;
  }
  function paceCard(p) {
    const name = P.fmtPeriod(p.period).split(' ')[0];
    const pctMonth = Math.round((p.daysElapsed / p.daysInMonth) * 100);
    let insight, sub;
    if (p.budget === null) {
      insight = `<div class="insight">${rp(p.actual)} <span class="muted small">terpakai bulan ini</span></div>`;
      sub = P.isOwner()
        ? `<div class="notice notice-info">${I('wallet')}<span>Atur anggaran supaya terlihat apakah pengeluaran sesuai rencana.</span></div><a class="btn btn-primary btn-block u-mt-2" href="#/budgets/${p.period}">Atur anggaran bulan ini</a>`
        : `<div class="notice notice-info">${I('info')}<span>Pemilik rumah tangga belum mengatur anggaran bulan ini.</span></div>`;
    } else {
      const ahead = p.difference > 0;
      const util = p.budget ? Math.round((p.actual / p.budget) * 1000) / 10 : 0;
      insight = `<div class="insight ${ahead ? 'warn' : 'ok'}">${I(ahead ? 'alert' : 'check')}<span>${P.formatIDR(Math.abs(p.difference))} ${ahead ? 'di atas' : 'di bawah'} rencana</span></div>
        <p class="small muted u-mt-1">${util.toLocaleString('id-ID')}% anggaran terpakai per hari ini, ${ahead ? 'padahal' : 'sementara'} bulan baru berjalan ${pctMonth}% (${p.daysElapsed} dari ${p.daysInMonth} hari).</p>`;
      const rem = p.budget - p.actual;
      sub = `<div class="week-figures"><div><span>${rem < 0 ? 'Melebihi anggaran' : 'Sisa anggaran'}</span><strong ${rem < 0 ? 'class="u-danger"' : ''}>${rp(rem)}</strong></div>
        <div class="u-text-right"><span>Anggaran</span><strong>${rp(p.budget)}</strong></div></div>`;
    }
    return `<section class="card" aria-labelledby="pace-h"><div class="card-head"><h2 id="pace-h">Laju pengeluaran ${name}</h2><a class="link" href="#/budgets/${p.period}">Detail</a></div>
      ${insight}${paceChart(p)}${sub}</section>`;
  }
  S.overview = () => {
    const d = P.dashboard();
    const p = P.pace(P.periodOf(d.asOf), d.asOf);
    const noTx = !P.txs().length;
    const body = noTx && P.st.state === 'empty'
      ? `<div class="card">${empty('inbox', 'Belum ada transaksi', 'Catat pengeluaran pertamamu. Cukup nama barang dan harga.', `<button class="btn btn-primary" data-action="quick">${I('plus')}Catat pengeluaran</button>`)}</div>`
      : `${P.mvp3 ? P.mvp3.overviewCards() : ''}<div class="grid-2">${weekCard(d.currentWeek)}${paceCard(p)}</div>
        <div class="grid-main"><section class="card"><div class="card-head"><h2>Transaksi terakhir</h2><a class="link" href="#/transactions">Lihat semua</a></div><div class="list">${d.recent.map(txRow).join('')}</div></section>
          <div class="stack u-gap-4"><section class="card"><div class="card-head"><h2>Dibanding minggu lalu</h2></div><div class="stack u-gap-1">${changeLine(d.weekChange)}</div>
            <p class="xs muted u-mt-2">Minggu ini sejauh ini ${P.formatIDR(d.currentWeek.actual)} · minggu lalu ${P.formatIDR(d.previousWeekActual)}</p></section>
          <section class="card"><div class="card-head"><h2>Kategori bulan ini</h2></div>${hbars(d.categories.slice(0, 5))}</section></div></div>`;
    return shell('overview', 'Ringkasan', body, { sub: esc(P.st.data.household.name) + ' · ' + P.fmtDay(d.asOf) });
  };

  // ── S-06 Form pengeluaran (one sheet: quick by default, details optional) ──
  function pills(items, action, i, label) {
    if (!items.length) return '';
    return `<div class="pills" role="group" aria-label="${label}">${items.map((v) =>
      `<button type="button" class="pill" data-action="${action}" data-i="${i}" data-v="${esc(v.value)}">${esc(v.label)}</button>`).join('')}</div>`;
  }
  function lineOf(it) {
    const q = P.parseQty(it.qty || '1'), p = P.parseIDR(it.price);
    return q !== null && p !== null ? P.computeItem(q, it.basis, p) : null;
  }
  function entryItem(it, i, count) {
    const amount = P.parseIDR(it.price);
    const line = lineOf(it);
    const nameSug = P.itemSuggestions(it.name, 5).map((s) => ({ value: s.name, label: s.name }));
    const priceSug = it.price ? [] : P.priceSuggestions(it.name, 3).map((v) => ({ value: String(v), label: P.formatIDR(v) }));
    const err = P.st.sheet.err;
    const head = count > 1 ? `<div class="row between"><strong class="small">Item ${i + 1}</strong><button type="button" class="icon-btn" data-action="rm-item" data-i="${i}" aria-label="Hapus item ${i + 1}">${I('trash')}</button></div>` : '';
    return `<div class="${count > 1 ? 'item-card' : 'stack-md'}">${head}
      <div class="field"><label for="e-n-${i}">Nama barang</label><input class="input" id="e-n-${i}" data-ei="${i}" data-k="name" value="${esc(it.name)}" placeholder="mis. Teh, Ayam" autocomplete="off" ${(err && !it.name.trim()) || mv(i, 'name') ? 'aria-invalid="true"' : ''}>
        ${P.mvp2 ? P.mvp2.issuesFor(P.st.sheet, i, 'name') : ''}${pills(nameSug, 'sug-name', i, 'Saran nama barang')}${err && !it.name.trim() ? '<span class="error-text">Isi nama barang.</span>' : ''}</div>
      <div class="field"><label for="e-p-${i}">${it.basis === 'unit' && it.open ? 'Harga per ' + esc(it.unit || 'satuan') : 'Harga'}</label>
        <div class="input-prefix"><span>Rp</span><input class="input num" id="e-p-${i}" data-ei="${i}" data-k="price" inputmode="decimal" value="${esc(it.price)}" placeholder="10k, 24.000, 1,5jt" autocomplete="off" ${(err && amount === null) || mv(i, 'price') ? 'aria-invalid="true"' : ''}></div>
        ${P.mvp2 ? P.mvp2.issuesFor(P.st.sheet, i, 'price') : ''}
        ${pills(priceSug, 'sug-price', i, 'Saran harga')}
        <span class="help num" data-out="amt-${i}">${amount !== null ? '= ' + P.formatIDR(amount) + (line && line.subtotal !== amount ? ' · subtotal ' + P.formatIDR(line.subtotal) : '') : 'Boleh pakai k / rb / jt.'}</span>
        ${err && amount === null ? '<span class="error-text">Harga belum valid.</span>' : ''}</div>
      <details class="more" ${it.open ? 'open' : ''} data-action="toggle-item" data-i="${i}"><summary>Jumlah & satuan <span class="muted">(opsional)</span></summary>
        <div class="stack u-gap-3 u-mt-3"><div class="item-grid">
          <div class="field"><label for="e-q-${i}">Jumlah</label><input class="input num" id="e-q-${i}" data-ei="${i}" data-k="qty" inputmode="decimal" value="${esc(it.qty)}"></div>
          <div class="field"><label for="e-u-${i}">Satuan</label><input class="input" id="e-u-${i}" data-ei="${i}" data-k="unit" value="${esc(it.unit)}" list="units" ${mv(i, 'unit') ? 'aria-invalid="true"' : ''}></div></div>
          ${P.mvp2 ? P.mvp2.issuesFor(P.st.sheet, i, 'unit') : ''}
          <div class="field"><span class="label">Harga di atas adalah</span><div class="seg" role="group">
            <button type="button" data-action="basis" data-i="${i}" data-v="total" aria-pressed="${it.basis === 'total'}">Total</button>
            <button type="button" data-action="basis" data-i="${i}" data-v="unit" aria-pressed="${it.basis === 'unit'}">Harga per satuan</button></div></div>
        </div></details>${(it.notes || []).length ? `<span class="help">${it.notes.map(esc).join(' · ')}</span>` : ''}</div>`;
  }
  const mv = (i, f) => (P.st.sheet.issues || []).some((x) => x.item === i && x.field === f);
  function entrySheet(sh) {
    const cats = P.st.data.categories.filter((c) => !c.archived || c.id === sh.category);
    const total = sh.items.reduce((a, it) => a + ((lineOf(it) || {}).subtotal || 0), 0);
    const first = entryItem(sh.items[0], 0, sh.items.length);
    const rest = sh.items.slice(1).map((it, j) => entryItem(it, j + 1, sh.items.length)).join('');
    return `<div class="overlay" data-action="close-sheet-bg"><div class="sheet sheet-form" role="dialog" aria-modal="true" aria-labelledby="et" data-stop>
      <div class="grab"></div><div class="sheet-head"><h2 id="et">${sh.editingId ? 'Ubah transaksi' : sh.type === 'income' ? 'Catat pemasukan' : 'Catat pengeluaran'}</h2><button class="icon-btn" data-action="close-sheet" aria-label="Tutup">${I('x')}</button></div>
      ${P.mvp3 ? P.mvp3.typeSwitch(sh) : ''}${sh.type === 'income' ? P.mvp3.incomeForm(sh) : `${P.mvp2 ? P.mvp2.modeSwitch(sh) : ''}
      ${sh.mode === 'text' ? P.mvp2.textPanel(sh) : `<form class="form" data-action="entry-save" novalidate>
        ${P.mvp2 ? P.mvp2.draftBanner(sh) : ''}${sh.draft ? '<button type="button" class="link" data-action="show-raw">Lihat teks asli</button>' : ''}
        ${P.mvp2 ? P.mvp2.sheetIssues(sh, ['line', 'columns', 'items']) : ''}
        ${first}
        <div class="item-grid">
          <div class="field"><label for="e-cat">Kategori</label><select class="select" id="e-cat" data-sbind="category" ${(sh.issues || []).some((x) => x.field === 'category') ? 'aria-invalid="true"' : ''}>${cats.map((c) => `<option value="${c.id}" ${c.id === sh.category ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select>
            ${sh.categoryNote ? `<span class="help">${esc(sh.categoryNote)}</span>` : ''}</div>
          <div class="field"><label for="e-date">Tanggal</label><input class="input" type="date" id="e-date" data-sbind="date" max="${P.today()}" value="${sh.date}" ${(sh.issues || []).some((x) => x.field === 'date') ? 'aria-invalid="true"' : ''}></div></div>
        ${P.mvp2 ? P.mvp2.sheetIssues(sh, ['category', 'date']) : ''}
        ${rest}
        <button type="button" class="btn btn-ghost add-item" data-action="add-item">${I('plus')}Tambah item lain <span class="muted small">(seperti nota belanja)</span></button>
        <details class="more" ${sh.showMore ? 'open' : ''} data-action="toggle-more"><summary>Keterangan & catatan <span class="muted">(opsional)</span></summary>
          <div class="stack u-gap-3 u-mt-3"><div class="field"><label for="e-desc">Keterangan</label><input class="input" id="e-desc" data-sbind="description" value="${esc(sh.description)}" placeholder="mis. Belanja pasar"></div>
          <div class="field"><label for="e-notes">Catatan</label><textarea class="textarea" id="e-notes" data-sbind="notes">${esc(sh.notes)}</textarea></div></div></details>
        ${sh.formErr ? `<div class="notice notice-danger">${I('alert')}<span>${sh.formErr}</span></div>` : ''}
        <div class="sheet-foot"><div><div class="xs muted">Total${sh.items.length > 1 ? ' · ' + sh.items.length + ' item' : ''}</div><div class="num total" data-out="total">${P.formatIDR(total)}</div></div>
          <button class="btn btn-primary" type="submit">${sh.editingId ? 'Simpan perubahan' : 'Simpan'}</button></div>
      </form>`}`}</div></div>`;
  }

  // ── S-08 Transaksi ──────────────────────────────────────────────────
  function rangeOf(f) {
    const t = P.today(), cur = P.periodOf(t);
    if (f.range === 'this-month') return [P.periodFirst(cur), t];
    if (f.range === 'last-month') { const p = P.addPeriod(cur, -1); return [P.periodFirst(p), P.periodLast(p)]; }
    if (f.range === 'custom') return [f.from || '2000-01-01', f.to || t];
    return ['2000-01-01', t];
  }
  S.transactions = () => {
    const f = P.st.filters;
    const q = f.q.trim().toLowerCase();
    const [from, to] = rangeOf(f);
    const badRange = f.range === 'custom' && f.from && f.to && f.from > f.to;
    const list = badRange ? [] : [...P.txs()].filter((t) => t.date >= from && t.date <= to && (!f.category || t.categoryId === f.category) &&
      (!q || (t.description || '').toLowerCase().includes(q) || t.items.some((it) => it.name.toLowerCase().includes(q))))
      .sort((a, b) => b.date.localeCompare(a.date) || b.createdAt.localeCompare(a.createdAt));
    const months = {};
    list.forEach((t) => { const m = (months[P.periodOf(t.date)] = months[P.periodOf(t.date)] || {}); (m[t.date] = m[t.date] || []).push(t); });
    const sum = (ts) => ts.reduce((a, t) => a + t.total, 0);
    const groups = Object.entries(months).map(([p, days]) => {
      const all = Object.values(days).flat();
      return `<div class="month-head"><span>${P.fmtPeriod(p)}</span><span class="num">${P.formatIDR(sum(all))} · ${all.length} transaksi</span></div>` +
        Object.entries(days).map(([d, ts]) => `<div class="day-head"><span>${P.fmtDay(d)}</span><span class="num">${P.formatIDR(sum(ts))}</span></div>${ts.map(txRow).join('')}`).join('');
    }).join('');
    const opt = (v, l) => `<option value="${v}" ${f.range === v ? 'selected' : ''}>${l}</option>`;
    const filters = `<div class="card stack u-gap-3">
      <div class="input-prefix"><span>${I('search', 'class="ic-sm"')}</span><input class="input" id="f-q" type="search" data-filter="q" value="${esc(f.q)}" placeholder="Cari keterangan atau nama barang" aria-label="Cari transaksi"></div>
      <div class="item-grid"><div class="field"><label for="f-range">Periode</label><select class="select" id="f-range" data-filter="range">${opt('all', 'Semua waktu')}${opt('this-month', 'Bulan ini')}${opt('last-month', 'Bulan lalu')}${opt('custom', 'Pilih tanggal…')}</select></div>
        <div class="field"><label for="f-cat">Kategori</label><select class="select" id="f-cat" data-filter="category"><option value="">Semua kategori</option>${P.st.data.categories.map((c) => `<option value="${c.id}" ${f.category === c.id ? 'selected' : ''}>${esc(c.name)}${c.archived ? ' (diarsipkan)' : ''}</option>`).join('')}</select></div></div>
      ${f.range === 'custom' ? `<div class="item-grid"><div class="field"><label for="f-from">Dari tanggal</label><input class="input" type="date" id="f-from" data-filter="from" max="${P.today()}" value="${f.from || ''}"></div>
        <div class="field"><label for="f-to">Sampai tanggal</label><input class="input" type="date" id="f-to" data-filter="to" max="${P.today()}" value="${f.to || ''}"></div></div>
        ${badRange ? '<span class="error-text">Tanggal awal harus sebelum tanggal akhir.</span>' : ''}` : ''}
      ${list.length ? `<div class="filter-sum"><span>${list.length} transaksi${f.range !== 'all' ? ` · ${P.fmtDate(from === '2000-01-01' ? list[list.length - 1].date : from)} – ${P.fmtDate(to)}` : ''}</span><strong class="num">${P.formatIDR(sum(list))}</strong></div>` : ''}</div>`;
    const body = filters + `<div class="card card-flush">${list.length ? `<div class="list">${groups}</div>` :
      P.txs().length ? empty('search', 'Tidak ada yang cocok', 'Coba kata kunci, periode, atau kategori lain.', `<button class="btn btn-secondary" data-action="clear-filters">Hapus filter</button>`)
        : empty('inbox', 'Belum ada transaksi', 'Catat pengeluaran pertama supaya ringkasan dan target mingguan bisa dihitung.', `<button class="btn btn-primary" data-action="quick">${I('plus')}Catat pengeluaran</button>`)}</div>`;
    return shell('transactions', 'Transaksi', body, { sub: 'Riwayat pengeluaran rumah tangga', actions: `<a class="btn btn-secondary btn-sm" href="#/transactions/import">${I('inbox')}Impor</a>` });
  };

  // ── S-09 Detail transaksi ───────────────────────────────────────────
  S.detail = (id) => {
    const t = P.st.data.transactions.find((x) => x.id === id);
    if (!t) return shell('transactions', 'Transaksi', `<div class="card">${empty('search', 'Transaksi tidak ditemukan', 'Mungkin sudah dihapus.', '<a class="btn btn-secondary" href="#/transactions">Kembali</a>')}</div>`, { back: '#/transactions' });
    const c = P.cat(t.categoryId);
    const mod = P.canModify(t);
    const rows = t.items.map((it) => `<tr><td>${esc(it.name)} ${P.mvp2 ? P.mvp2.priceBadge(P.priceChange(it, t.date, t.createdAt)) : ''}<div class="xs muted">${P.formatQty(it.qtyMilli)} ${esc(it.unit)} × ${P.formatIDR(it.unitPrice)}${it.basis === 'total' ? ' (dari total)' : ''}</div></td><td class="r">${P.formatIDR(it.subtotal)}</td></tr>`).join('');
    const body = `<div class="grid-main"><div class="card">
        <div class="row u-gap-3 u-mb-3">${catIcon(c, 44)}<div><div class="u-semibold">${esc(P.txTitle(t))}</div><div class="small muted">${esc(c.name)}${c.archived ? ' (diarsipkan)' : ''} · ${P.fmtDay(t.date)}</div></div></div>
        <div class="table-wrap"><table class="data"><thead><tr><th>Item</th><th class="r">Subtotal</th></tr></thead><tbody>${rows}</tbody>
        <tfoot><tr><td><strong>Total</strong></td><td class="r"><strong>${P.formatIDR(t.total)}</strong></td></tr></tfoot></table></div></div>
      <div class="card stack"><dl class="u-m-0"><div class="kv"><dt>Dicatat oleh</dt><dd>${avatar(P.user(t.createdBy), 'sm')}${P.user(t.createdBy).name}</dd></div><div class="kv"><dt>Sumber</dt><dd>Web</dd></div><div class="kv"><dt>Jumlah item</dt><dd>${t.items.length}</dd></div></dl>
        ${mod ? `<button class="btn btn-secondary btn-block" data-action="edit-tx" data-id="${t.id}">${I('edit')}Ubah</button>
          <button class="btn btn-danger btn-block" data-action="ask-delete" data-id="${t.id}">${I('trash')}Hapus</button>`
          : `<div class="notice notice-info">${I('info')}<span>Hanya ${P.user(t.createdBy).name.split(' ')[0]} atau pemilik rumah tangga yang bisa mengubah transaksi ini.</span></div>`}</div></div>`;
    return shell('transactions', 'Detail transaksi', body, { back: '#/transactions' });
  };

  // ── S-10 Anggaran ───────────────────────────────────────────────────
  S.budget = (period) => {
    const b = P.budget(period);
    const m = P.month(period);
    const nav = `<div class="row between card u-p-2"><a class="icon-btn" href="#/budgets/${P.addPeriod(period, -1)}" aria-label="Bulan sebelumnya">${I('back')}</a>
      <strong>${P.fmtPeriod(period)}</strong><a class="icon-btn" href="#/budgets/${P.addPeriod(period, 1)}" aria-label="Bulan berikutnya">${I('next')}</a></div>`;
    if (!b) {
      const last = P.budget(P.addPeriod(period, -1));
      const body = nav + `<div class="card">${empty('wallet', 'Belum ada anggaran untuk ' + P.fmtPeriod(period),
        P.isOwner() ? 'Target mingguan dihitung otomatis dari anggaran bulanan.' : 'Pemilik rumah tangga belum mengatur anggaran bulan ini.',
        P.isOwner() ? `<button class="btn btn-primary" data-action="budget-edit" data-period="${period}" data-prefill="${last ? last.amount : ''}">Atur anggaran${last ? ' (usul: ' + P.formatIDR(last.amount) + ')' : ''}</button>` : '')}</div>`;
      return shell('budgets', 'Anggaran', body);
    }
    const segs = P.budgetSegments(period);
    const rows = segs.map((s) => {
      const over = s.target !== null && s.actual > s.target && s.status !== 'planned';
      return `<tr class="${s.status === 'current' ? 'is-current' : ''}"><td>${P.fmtRange(s.start, s.end)}<span class="sub">${s.days} hari</span></td>
        <td class="r">${s.target === null ? '<span class="muted">Tidak dilacak</span>' : P.formatIDR(s.target)}</td>
        <td class="r">${s.status === 'planned' ? '<span class="muted">—</span>' : P.formatIDR(s.actual)}${over ? `<div><span class="badge badge-warn">${I('alert')}Di atas target</span></div>` : ''}</td>
        <td>${statusBadge(s.status)}</td></tr>`;
    }).join('');
    const revs = b.revisions.slice().reverse().map((r) => `<div class="list-row"><span class="grow"><span class="title u-block">${P.formatIDR(r.amount)}</span>
      <span class="meta">Revisi ${r.n} · ${P.user(r.by).name.split(' ')[0]} · ${P.fmtDate(r.at)}${r.reason ? ' · “' + esc(r.reason) + '”' : ''}</span></span></div>`).join('');
    const body = nav + `<div class="grid-main"><div class="stack u-gap-4">
        <section class="card"><div class="card-head"><h2>Anggaran bulanan</h2>${P.isOwner() ? `<button class="btn btn-secondary" data-action="budget-edit" data-period="${period}" data-prefill="${b.amount}">${I('edit')}Ubah</button>` : ''}</div>
          <div class="hero">${rp(b.amount)}</div>
          <div class="progress u-mt-3 ${m.utilization >= 90 ? 'warn' : ''}"><span style="width:${Math.min(100, m.utilization)}%"></span></div>
          <div class="week-figures"><div><span>Terpakai</span><strong>${rp(m.actual)} (${m.utilization.toLocaleString('id-ID')}%)</strong></div><div class="u-text-right"><span>${m.over ? 'Melebihi' : 'Sisa'}</span><strong ${m.over ? 'class="u-danger"' : ''}>${rp(m.remaining)}</strong></div></div></section>
        <section class="card"><div class="card-head"><h2>Target per minggu</h2></div>
          <p class="xs muted u-mb-2">Target minggu yang sudah lewat dan yang sedang berjalan tidak berubah. Sisa anggaran dibagi ke minggu berikutnya sesuai jumlah hari.</p>
          <div class="table-wrap"><table class="data"><thead><tr><th>Minggu</th><th class="r">Target</th><th class="r">Realisasi</th><th>Status</th></tr></thead><tbody>${rows}</tbody></table></div></section></div>
      <section class="card"><div class="card-head"><h2>Riwayat anggaran</h2></div><div class="list">${revs}</div></section></div>`;
    return shell('budgets', 'Anggaran', body);
  };
  function budgetSheet(sh) {
    const b = P.budget(sh.period);
    const amt = P.parseIDR(sh.amount);
    let preview = '';
    if (b && amt !== null && amt !== b.amount) {
      const segs = P.budgetSegments(sh.period);
      const next = P.previewChange(segs, amt, P.today(), P.actual).filter((s) => s.status === 'planned');
      preview = next.length ? `<div class="notice notice-info">${I('info')}<div>Target minggu berikutnya menjadi:<br>${next.map((s) => `<strong class="num">${P.fmtRange(s.start, s.end)}: ${P.formatIDR(s.target)}</strong>`).join('<br>')}<br><span class="xs">Target minggu ini dan yang sudah lewat tetap.</span></div></div>`
        : `<div class="notice notice-info">${I('info')}<span>Tidak ada minggu berikutnya di bulan ini, jadi hanya riwayat anggaran yang berubah.</span></div>`;
    }
    return `<div class="overlay" data-action="close-sheet-bg"><div class="sheet" role="dialog" aria-modal="true" aria-labelledby="bt" data-stop>
      <div class="grab"></div><div class="sheet-head"><h2 id="bt">${b ? 'Ubah' : 'Atur'} anggaran ${P.fmtPeriod(sh.period)}</h2><button class="icon-btn" data-action="close-sheet" aria-label="Tutup">${I('x')}</button></div>
      <form class="form" data-action="budget-save" novalidate>
        <div class="field"><label for="b-amt">Jumlah anggaran</label><div class="input-prefix"><span>Rp</span><input class="input num" id="b-amt" data-bind="amount" inputmode="decimal" value="${esc(sh.amount)}"></div>
          <span class="help num" data-out="amount">${amt !== null ? '= ' + P.formatIDR(amt) : 'Boleh pakai k / rb / jt.'}</span></div>
        <div class="field"><label for="b-r">Alasan (opsional)</label><input class="input" id="b-r" data-bind="reason" value="${esc(sh.reason || '')}" placeholder="mis. Ada arisan bulan ini"></div>
        <div data-out="preview">${preview}</div>
        <button class="btn btn-primary btn-block" type="submit">Simpan</button></form></div></div>`;
  }

  // ── S-11 Laporan mingguan ───────────────────────────────────────────
  function reportTabs(active) {
    return `<div class="seg" role="tablist"><a class="u-no-underline" role="tab" href="#/reports/weekly"><button tabindex="-1" aria-pressed="${active === 'weekly'}">Mingguan</button></a>
      <a class="u-no-underline" role="tab" href="#/reports/monthly/2026-11"><button tabindex="-1" aria-pressed="${active === 'monthly'}">Bulanan</button></a>
      <a class="u-no-underline" role="tab" href="#/reports/trends"><button tabindex="-1" aria-pressed="false">Tren</button></a></div>`;
  }
  S.weekly = () => {
    const ws = P.weeks(P.addDays(P.mondayOf(P.today()), -7 * 7), 8); // 8 weeks ending with the current week
    const rows = ws.slice().reverse().map((w) => `<tr class="${w.status === 'current' ? 'is-current' : ''}"><td>${P.fmtRange(w.weekStart, w.weekEnd)}<div class="u-mt-1">${statusBadge(w.status)}</div></td>
      <td class="r">${w.target === null ? '<span class="muted">—</span>' : P.formatIDR(w.target)}${w.untracked && w.target !== null ? '<div class="xs muted">sebagian</div>' : ''}</td>
      <td class="r">${P.formatIDR(w.actual)}</td>
      <td class="r">${w.difference === null ? '—' : `<span class="${w.difference < 0 ? 'u-warning' : ''}">${P.formatIDR(w.difference)}</span>`}</td>
      <td class="r">${w.change ? (w.change.percent === null ? '—' : (w.change.percent > 0 ? '+' : '') + w.change.percent.toLocaleString('id-ID') + '%') : '—'}</td></tr>`).join('');
    const body = `${reportTabs('weekly')}<section class="card"><div class="card-head"><h2>Realisasi vs target, 8 minggu terakhir</h2></div>${weeklyChart(ws)}</section>
      <section class="card"><div class="card-head"><h2>Tabel mingguan</h2></div><div class="table-wrap"><table class="data"><thead><tr><th>Minggu</th><th class="r">Target</th><th class="r">Realisasi</th><th class="r">Selisih</th><th class="r">vs minggu lalu</th></tr></thead><tbody>${rows}</tbody></table></div>
      <p class="xs muted u-mt-2">Selisih = target − realisasi. Negatif berarti di atas target.</p></section>`;
    return shell('reports', 'Laporan', body);
  };

  // ── S-12 Laporan bulanan ────────────────────────────────────────────
  S.monthly = (period) => {
    const m = P.month(period);
    const first = P.periodFirst(period), last = P.periodLast(period);
    const cats = P.categoryBreakdown(first, last);
    const segs = P.budgetSegments(period);
    const top = P.topItems(first, last, 10);
    const nav = `<div class="row between card u-p-2"><a class="icon-btn" href="#/reports/monthly/${P.addPeriod(period, -1)}" aria-label="Bulan sebelumnya">${I('back')}</a>
      <strong>${P.fmtPeriod(period)}</strong><a class="icon-btn" href="#/reports/monthly/${P.addPeriod(period, 1)}" aria-label="Bulan berikutnya">${I('next')}</a></div>`;
    const summary = `<section class="card"><div class="grid-2">
      <div><div class="hero-label">Pengeluaran</div><div class="hero">${rp(m.actual)}</div></div>
      <div><div class="hero-label">${m.budget === null ? 'Anggaran' : m.over ? 'Melebihi anggaran' : 'Sisa anggaran'}</div><div class="hero ${m.over ? 'u-danger' : ''}">${m.budget === null ? '<span class="muted t-heading">Belum diatur</span>' : rp(m.remaining)}</div>
        ${m.budget !== null ? `<div class="xs muted">dari ${P.formatIDR(m.budget)} · ${m.utilization.toLocaleString('id-ID')}% terpakai</div>` : ''}</div></div></section>`;
    const weeksTable = segs ? `<section class="card"><div class="card-head"><h2>Per minggu</h2></div><div class="table-wrap"><table class="data"><thead><tr><th>Minggu</th><th class="r">Target</th><th class="r">Realisasi</th></tr></thead><tbody>
      ${segs.map((s) => `<tr><td>${P.fmtRange(s.start, s.end)}</td><td class="r">${s.target === null ? '<span class="muted">Tidak dilacak</span>' : P.formatIDR(s.target)}</td><td class="r">${s.status === 'planned' ? '—' : P.formatIDR(s.actual)}</td></tr>`).join('')}</tbody></table></div></section>` : '';
    const body = `${reportTabs('monthly')}${nav}${summary}<div class="grid-2">
      <section class="card"><div class="card-head"><h2>Per kategori</h2></div>${hbars(cats)}</section>
      ${P.mvp2 ? (() => { const pc = P.mvp2.monthChanges(period); return `<section class="card"><div class="card-head"><h2>Harga berubah bulan ini</h2></div>${pc.length ? `<div class="table-wrap"><table class="data"><thead><tr><th>Barang</th><th class="r">Harga</th><th class="r">Selisih</th></tr></thead><tbody>
        ${pc.map((c) => `<tr><td>${esc(c.name)}<span class="sub">per ${esc(c.unit)}</span></td><td class="r">${P.formatIDR(c.prev)} → ${P.formatIDR(c.now)}</td><td class="r">${P.mvp2.priceBadge(c)}</td></tr>`).join('')}</tbody></table></div>` : '<p class="muted small u-m-0">Belum ada harga yang berubah dibanding pembelian sebelumnya.</p>'}</section>`; })() : ''}
      <section class="card"><div class="card-head"><h2>Barang terbesar</h2></div>${top.length ? `<table class="data"><thead><tr><th>Barang</th><th class="r">Dibeli</th><th class="r">Total</th></tr></thead><tbody>
        ${top.map((t) => `<tr><td>${esc(t.name)}</td><td class="r">${t.times}×</td><td class="r">${P.formatIDR(t.amount)}</td></tr>`).join('')}</tbody></table>` : '<p class="muted small">Belum ada pengeluaran.</p>'}</section></div>${weeksTable}`;
    return shell('reports', 'Laporan', body);
  };

  // ── S-13..S-16 Pengaturan ──────────────────────────────────────────
  S.settings = () => shell('settings', 'Pengaturan', `<div class="card card-list"><div class="list">
      ${[['users', 'Anggota & undangan', '#/settings/members'], ['tag', 'Kategori', '#/settings/categories'], ['home', 'Rumah tangga', '#/settings/household'], ['user', 'Profil', '#/settings/profile']]
        .map(([ic, l, h]) => `<a class="list-row" href="${h}"><span class="cat-icon cat-icon-neutral">${I(ic)}</span><span class="grow title">${l}</span>${I('next', 'class="ic-sm u-muted"')}</a>`).join('')}</div></div>`);
  S.members = () => {
    const d = P.st.data;
    const members = d.members.map((mb) => {
      const u = P.user(mb.userId);
      const me = mb.userId === P.meId();
      return `<div class="list-row">${avatar(u)}
        <span class="grow"><span class="title u-block">${u.name}${me ? ' (kamu)' : ''}</span><span class="meta">${u.email} · bergabung ${P.fmtDate(mb.joinedAt)}</span></span>
        <span class="badge ${mb.role === 'owner' ? 'badge-ok' : ''}">${mb.role === 'owner' ? 'Pemilik' : 'Anggota'}</span>
        ${P.isOwner() && !me ? `<button class="icon-btn" data-action="member-menu" data-id="${mb.id}" aria-label="Kelola ${u.name}">${I('more')}</button>` : ''}</div>`;
    }).join('');
    const pend = d.invitations.filter((i) => i.status === 'pending');
    const invites = P.isOwner() ? `<section class="card"><div class="card-head"><h2>Undang anggota</h2></div>
      <div class="stack u-gap-3">
        ${P.st.invitationUrl ? `<div class="notice notice-info">${I('link')}<div class="grow"><strong>Tautan undangan dibuat</strong> (hanya ditampilkan sekali, berlaku 72 jam)<div class="num u-break u-mt-1">${P.st.invitationUrl}</div>
          <button class="btn btn-secondary u-mt-2" data-action="copy-link">${I('copy')}Salin tautan</button></div></div>` : ''}
        <button class="btn btn-secondary btn-block" data-action="make-link">${I('link')}Buat tautan undangan</button>
        <form class="row invite-row" data-action="invite-email"><div class="field u-flex-1"><label for="ie">Atau undang lewat email</label><input class="input" id="ie" type="email" placeholder="nama@email.com"></div>
          <button class="btn btn-primary" type="submit">${I('mail')}Kirim</button></form></div></section>
      <section class="card"><div class="card-head"><h2>Undangan tertunda</h2></div>${pend.length ? `<div class="list">${pend.map((i) => `<div class="list-row">
        <span class="cat-icon cat-icon-neutral">${I(i.kind === 'email' ? 'mail' : 'link')}</span>
        <span class="grow"><span class="title u-block">${i.email || 'Tautan undangan'}</span><span class="meta">Berlaku sampai ${P.fmtDate(i.expiresAt)}</span></span>
        <button class="btn btn-ghost" data-action="resend" data-id="${i.id}">Kirim ulang</button><button class="btn btn-ghost btn-ghost-danger" data-action="revoke" data-id="${i.id}">Cabut</button></div>`).join('')}</div>` : '<p class="small muted u-m-0">Tidak ada undangan tertunda.</p>'}</section>` : '';
    return shell('settings', 'Anggota & undangan', `<section class="card"><div class="card-head"><h2>Anggota (${d.members.length})</h2></div><div class="list">${members}</div></section>${invites}`, { back: '#/settings' });
  };
  S.categories = () => {
    const cs = P.st.data.categories;
    const row = (c) => `<div class="list-row">${catIcon(c)}<span class="grow"><span class="title u-block">${esc(c.name)}</span>
      <span class="meta">${c.archived ? 'Diarsipkan · tetap tampil di transaksi lama' : c.isDefault ? 'Bawaan' : 'Buatan sendiri'}</span></span>
      ${P.isOwner() ? (c.archived ? `<button class="btn btn-ghost" data-action="unarchive" data-id="${c.id}">Pulihkan</button>` : `<button class="icon-btn" data-action="cat-edit" data-id="${c.id}" aria-label="Ubah ${esc(c.name)}">${I('edit')}</button><button class="icon-btn" data-action="cat-archive" data-id="${c.id}" aria-label="Arsipkan ${esc(c.name)}">${I('archive')}</button>`) : ''}</div>`;
    const body = `${P.isOwner() ? '' : `<div class="notice notice-info">${I('info')}<span>Hanya pemilik rumah tangga yang bisa mengubah kategori.</span></div>`}
      <section class="card"><div class="card-head"><h2>Kategori aktif</h2>${P.isOwner() ? `<button class="btn btn-primary" data-action="cat-new">${I('plus')}Tambah</button>` : ''}</div><div class="list">${cs.filter((c) => !c.archived).map(row).join('')}</div></section>
      <section class="card"><div class="card-head"><h2>Diarsipkan</h2></div><div class="list">${cs.filter((c) => c.archived).map(row).join('') || '<p class="small muted">Tidak ada.</p>'}</div></section>`;
    return shell('settings', 'Kategori', body, { back: '#/settings' });
  };
  function categorySheet(sh) {
    return `<div class="overlay" data-action="close-sheet-bg"><div class="sheet" role="dialog" aria-modal="true" aria-labelledby="ct" data-stop>
      <div class="grab"></div><div class="sheet-head"><h2 id="ct">${sh.id ? 'Ubah' : 'Tambah'} kategori</h2><button class="icon-btn" data-action="close-sheet" aria-label="Tutup">${I('x')}</button></div>
      <form class="form" data-action="cat-save" novalidate><div class="field"><label for="c-n">Nama kategori</label><input class="input" id="c-n" data-bind="name" value="${esc(sh.name)}" ${sh.err ? 'aria-invalid="true"' : ''}>
        ${sh.err ? `<span class="error-text">${sh.err}</span>` : ''}</div>
        <button class="btn btn-primary btn-block" type="submit">Simpan</button></form></div></div>`;
  }
  S.household = () => {
    const h = P.st.data.household;
    const body = `<section class="card form">${P.isOwner() ? '' : `<div class="notice notice-info">${I('info')}<span>Hanya pemilik yang bisa mengubah pengaturan ini.</span></div>`}
        <div class="field"><label for="h-n">Nama rumah tangga</label><input class="input" id="h-n" value="${esc(h.name)}" ${P.isOwner() ? '' : 'disabled'}></div>
        <div class="field"><label for="h-tz">Zona waktu</label><select class="select" id="h-tz" ${P.isOwner() ? '' : 'disabled'}><option>Asia/Jakarta (WIB)</option><option>Asia/Makassar (WITA)</option><option>Asia/Jayapura (WIT)</option></select>
          <span class="help">Menentukan kapan hari dan minggu berganti. Target yang sudah lewat tidak dihitung ulang.</span></div>
        ${P.isOwner() ? '<button class="btn btn-primary" data-action="toast" data-msg="Pengaturan disimpan">Simpan</button>' : ''}</section>
      ${P.mvp3 ? P.mvp3.periodSection() : ''}
      <section class="card"><div class="card-head"><h2>Keluar dari rumah tangga</h2></div><p class="small muted u-m-0">Transaksi yang sudah kamu catat tetap ada di rumah tangga ini.</p>
        <button class="btn btn-danger" data-action="leave">${I('logout')}Keluar dari ${esc(h.name)}</button></section>`;
    return shell('settings', 'Rumah tangga', body, { back: '#/settings' });
  };
  S.profile = () => {
    const u = P.user(P.meId());
    return shell('settings', 'Profil', `<section class="card stack-lg">
        <div class="profile-head">${avatar(u, 'lg')}<div class="stack u-gap-1"><span class="t-lead">${esc(u.name)}</span><span class="t-body-sm muted">${esc(u.email)} · ${P.isOwner() ? 'Pemilik' : 'Anggota'}</span></div></div>
        <div class="stack">
          <div class="photo-actions"><label class="btn btn-secondary btn-sm" for="p-photo">${I('camera')}${u.photo ? 'Ganti foto' : 'Tambah foto'}</label>
            <input class="sr-only" type="file" id="p-photo" accept="image/jpeg,image/png,image/webp" data-action="photo">
            ${u.photo ? `<button class="btn btn-danger btn-sm" data-action="remove-photo">${I('trash')}Hapus foto</button>` : ''}</div>
          <span class="help">JPG, PNG, atau WebP, maks. 5 MB. Foto dipotong persegi dan diperkecil ke 256×256 sebelum diunggah. Tanpa foto, inisial yang tampil.</span></div></section>
      <section class="card form"><div class="field"><label for="p-n">Nama</label><input class="input" id="p-n" value="${esc(u.name)}"></div>
      <div class="field"><label for="p-e">Email</label><input class="input" id="p-e" value="${u.email}" disabled><span class="help">Email belum bisa diubah di MVP 1.</span></div>
      <button class="btn btn-primary" data-action="toast" data-msg="Profil disimpan">Simpan</button></section>
      ${P.mvp2 ? P.mvp2.telegramCard() : ''}${P.mvp3 ? P.mvp3.remindersCard() : ''}
      <a class="btn btn-secondary btn-block" href="#/login">${I('logout')}Keluar</a>`, { back: '#/settings' });
  };

  // ── Dialogs ────────────────────────────────────────────────────────
  function confirmSheet(sh) {
    return `<div class="overlay" data-action="close-sheet-bg"><div class="sheet" role="alertdialog" aria-modal="true" aria-labelledby="cf" data-stop>
      <div class="grab"></div><h2 class="t-heading u-mb-2" id="cf">${sh.title}</h2><p class="muted small u-mb-4">${sh.text}</p>
      ${sh.alt ? `<button class="btn btn-secondary btn-block u-mb-2" data-action="${sh.alt.confirm}" data-id="${sh.id || ''}">${sh.alt.label}</button>` : ''}
      <div class="row u-gap-2"><button class="btn btn-secondary u-flex-1" data-action="close-sheet">Batal</button>
      <button class="btn ${sh.danger ? 'btn-danger' : 'btn-primary'} u-flex-1" data-action="${sh.confirm}" data-id="${sh.id || ''}">${sh.label}</button></div></div></div>`;
  }
  function sheet(sh) {
    if (!sh) return '';
    return { entry: entrySheet, budget: budgetSheet, category: categorySheet, confirm: confirmSheet }[sh.kind](sh);
  }

  S.__avatar = avatar; S.__txRow = txRow; S.__empty = empty; // exposed for the design-system page
  P.shell = shell; // used by screens-mvp2.js
  root.P = Object.assign(P, { screens: S, sheet, esc });
})(window);
