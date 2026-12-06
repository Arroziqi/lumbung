/* Design system page (#/design-system): living style guide rendered from the same
 * tokens and CSS as the prototype. Values shown are resolved at runtime ([data-var]). */
(function (root) {
  'use strict';
  const P = root.P, I = P.icon, esc = P.esc;

  const sec = (id, title, intro, body) => `<section class="card stack-lg" id="${id}" aria-labelledby="${id}-h">
    <div class="stack u-gap-1"><h2 class="ds-title" id="${id}-h">${title}</h2>${intro ? `<p class="t-body-sm muted">${intro}</p>` : ''}</div>${body}</section>`;
  const sub = (t) => `<h3 class="t-overline muted">${t}</h3>`;
  const v = (name) => `<code class="ds-code">${name}</code> <span class="ds-val" data-var="${name}"></span>`;
  const contrastOf = (theme, key) => {
    const t = P.tokens?.semantic?.[theme]?.color?.[key];
    return t?.$extensions?.contrast || '';
  };

  function swatches(keys) {
    return `<div class="ds-grid">${keys.map((k) => `<div class="ds-swatch"><span class="ds-chip" style="background:var(--color-${k})"></span>
      <div class="stack u-gap-1"><span class="t-label">${k}</span>${v('--color-' + k)}
      ${contrastOf(P.st.theme, k) ? `<span class="t-caption muted">Kontras: ${esc(contrastOf(P.st.theme, k))}</span>` : ''}</div></div>`).join('')}</div>`;
  }
  const scale = (prefix, keys, render) => `<div class="stack">${keys.map((k) => `<div class="ds-row">${render(prefix + k)}<span class="t-caption">${v(prefix + k)}</span></div>`).join('')}</div>`;

  P.screens.designSystem = function () {
    const types = [['display', 'Rp112.500'], ['title', 'Judul halaman desktop'], ['heading', 'Judul halaman ponsel · judul sheet'], ['lead', 'Subjudul, judul kosong'],
      ['body', 'Teks isi, nilai input'], ['body-sm', 'Teks sekunder, isi tabel'], ['label', 'Label form, tombol, tautan'], ['caption', 'Bantuan, meta, sumbu grafik'], ['overline', 'Kepala grup tanggal'], ['micro', 'Label navigasi bawah, sumbu grafik']];
    const nav = ['foundations', 'atoms', 'molecules', 'organisms'].map((s) => `<a class="pill u-no-underline" href="#/design-system" data-jump="${s}">${s[0].toUpperCase() + s.slice(1)}</a>`).join('');

    const foundations = `
      ${sub('Warna semantik (pakai ini di komponen)')}
      ${swatches(['bg', 'surface', 'surface-muted', 'surface-sunken', 'border', 'border-strong', 'text', 'text-muted', 'primary', 'primary-hover', 'on-primary', 'primary-soft', 'primary-text', 'tint', 'tint-text'])}
      ${sub('Status')}${swatches(['warning-soft', 'warning-text', 'warning-mark', 'danger-soft', 'danger-text', 'info-soft', 'info-text', 'focus-ring'])}
      ${sub('Grafik')}${swatches(['chart-actual', 'chart-reference', 'chart-target'])}
      ${sub('Kategori (identitas, selalu dengan nama)')}
      <div class="ds-grid">${P.st.data.categories.filter((c) => !c.archived).map((c) => `<div class="ds-swatch"><span class="cat-icon" style="background:${P.catColor(c)}">${I(c.icon)}</span><div class="stack u-gap-1"><span class="t-label">${esc(c.name)}</span>${v('--color-category-' + c.id)}</div></div>`).join('')}</div>
      ${sub('Tipografi (text styles)')}
      <div class="stack">${types.map(([k, ex]) => `<div class="ds-row ds-type"><span class="t-${k}">${ex}</span><span class="t-caption muted"><code class="ds-code">.t-${k}</code> · <span data-var="--type-${k}-size"></span> (desktop <span data-var="--type-${k}-size-desktop"></span>) / <span data-var="--type-${k}-line-height"></span> / <span data-var="--type-${k}-weight"></span></span></div>`).join('')}</div>
      ${sub('Spasi (grid 4 px)')}
      ${scale('--space-', ['1', '2', '3', '4', '5', '6', '8', '10', '12'], (n) => `<span class="ds-bar" style="width:var(${n})"></span>`)}
      ${sub('Radius')}
      ${scale('--radius-', ['xs', 'sm', 'md', 'lg', 'full'], (n) => `<span class="ds-box" style="border-radius:var(${n})"></span>`)}
      ${sub('Ketebalan garis (border)')}
      ${scale('--border-', ['default', 'focus', 'accent'], (n) => `<span class="ds-line" style="height:var(${n})"></span>`)}
      ${scale('--chart-stroke-', ['grid', 'reference', 'data'], (n) => `<span class="ds-line ds-line-chart" style="height:var(${n})"></span>`)}
      ${sub('Bayangan (elevation)')}
      <div class="ds-grid">${[['1', 'Kartu'], ['2', 'FAB, toast, tooltip'], ['3', 'Sheet, dialog']].map(([k, use]) => `<div class="ds-elev" style="box-shadow:var(--shadow-${k})"><span class="t-label">shadow-${k}</span><span class="t-caption muted">${use}</span></div>`).join('')}</div>
      ${sub('Ukuran ikon & target sentuh')}
      <div class="row u-gap-4">${['sm', 'md', 'lg'].map((k) => `<span class="row u-gap-2">${I('wallet', `style="width:var(--icon-${k});height:var(--icon-${k})"`)}<span class="t-caption">${v('--icon-' + k)}</span></span>`).join('')}
        <span class="t-caption">Target sentuh minimum ${v('--layout-touch-target')}</span></div>`;

    const atoms = `
      ${sub('Button — varian')}
      <div class="row u-gap-2 ds-wrap"><button class="btn btn-primary">${I('plus')}Primary</button><button class="btn btn-secondary">Secondary</button><button class="btn btn-ghost">Ghost</button><button class="btn btn-danger">${I('trash')}Danger</button><button class="link">Link</button></div>
      ${sub('Button — ukuran & state')}
      <div class="row u-gap-2 ds-wrap"><button class="btn btn-primary">Medium 44</button><button class="btn btn-primary btn-sm">Small 36</button><button class="btn btn-primary" disabled>Disabled</button><button class="icon-btn" aria-label="Contoh icon button">${I('settings')}</button></div>
      ${sub('Kontrol form — satu dasar untuk input, dropdown, tanggal, textarea')}
      <div class="ds-grid ds-grid-2">
        <div class="field"><label for="ds-i1">Default</label><input class="input" id="ds-i1" placeholder="Placeholder"></div>
        <div class="field"><label for="ds-i2">Terisi</label><input class="input" id="ds-i2" value="Telur"></div>
        <div class="field"><label for="ds-i3">Error</label><input class="input" id="ds-i3" value="abc" aria-invalid="true"><span class="error-text">Harga belum valid.</span></div>
        <div class="field"><label for="ds-i4">Disabled</label><input class="input" id="ds-i4" value="ani@mail.com" disabled></div>
        <div class="field"><label for="ds-s1">Dropdown</label><select class="select" id="ds-s1"><option>Belanja Dapur</option><option>Makan & Minum</option></select></div>
        <div class="field"><label for="ds-d1">Tanggal</label><input class="input" type="date" id="ds-d1" value="${P.today()}" max="${P.today()}"></div>
        <div class="field"><label for="ds-t1">Textarea</label><textarea class="textarea" id="ds-t1" placeholder="Catatan"></textarea></div>
        <div class="field"><label for="ds-i5">Fokus (klik)</label><input class="input" id="ds-i5" placeholder="Klik untuk lihat focus ring"><span class="help">Border biru + ring 2 px.</span></div>
      </div>
      ${sub('Badge (status: selalu ada teks)')}
      <div class="row u-gap-2 ds-wrap"><span class="badge">Selesai</span><span class="badge badge-ok">${I('check')}Berjalan</span><span class="badge badge-info">Akan datang</span><span class="badge badge-warn">${I('alert')}Di atas target</span><span class="badge badge-danger">Melebihi anggaran</span></div>
      ${sub('Pill (saran) · Avatar (foto / inisial)')}
      <div class="row u-gap-2 ds-wrap"><button class="pill">Telur</button><button class="pill">Rp28.000</button>
        <span class="row u-gap-2">${['sm', 'md', 'lg'].map((s) => `<span>${P.screens.__avatar(P.users.ani, s)}</span>`).join('')}${['sm', 'md', 'lg'].map((s) => `<span>${P.screens.__avatar({ name: 'Budi Santoso' }, s)}</span>`).join('')}</span></div>
      ${sub('Progress · Skeleton · Ikon kategori')}
      <div class="ds-grid ds-grid-2"><div class="stack"><div class="progress"><span style="width:62%"></span></div><div class="progress warn"><span style="width:96%"></span></div></div>
        <div class="stack"><div class="skel skel-line"></div><div class="skel" style="height:24px"></div></div></div>`;

    const molecules = `
      ${sub('Field + prefix + saran')}
      <div class="field" style="max-width:420px"><label for="ds-m1">Harga</label><div class="input-prefix"><span>Rp</span><input class="input num" id="ds-m1" placeholder="10k, 24.000, 1,5jt"></div>
        <div class="pills"><button class="pill">Rp10.000</button><button class="pill">Rp28.000</button><button class="pill">Rp50.000</button></div><span class="help">= Rp28.000</span></div>
      ${sub('Segmented · Collapsible')}
      <div class="ds-grid ds-grid-2"><div><div class="seg" role="group"><button aria-pressed="true">Total</button><button aria-pressed="false">Harga per satuan</button></div></div>
        <details class="more"><summary>Jumlah & satuan <span class="muted">(opsional)</span></summary><p class="t-body-sm muted">Isi opsional.</p></details></div>
      ${sub('Notice')}
      <div class="stack"><div class="notice notice-info">${I('info')}<span>Info: belum ada target karena anggaran belum diatur.</span></div>
        <div class="notice notice-warn">${I('alert')}<span>Peringatan: pengeluaran di atas rencana.</span></div>
        <div class="notice notice-danger">${I('alert')}<span>Error: gagal memuat data.</span></div></div>
      ${sub('List row · Key–value · Insight')}
      <div class="ds-grid ds-grid-2"><div class="list">${P.screens.__txRow(P.st.data.transactions.find((t) => t.items.length > 3))}</div>
        <dl class="u-m-0"><div class="kv"><dt>Dicatat oleh</dt><dd>${P.screens.__avatar(P.users.ani, 'sm')}Ani Lestari</dd></div><div class="kv"><dt>Sumber</dt><dd>Web</dd></div></dl></div>
      <div class="ds-grid ds-grid-2"><div class="insight warn">${I('alert')}<span>Rp178.333 di atas rencana</span></div><div class="insight ok">${I('check')}<span>Rp42.000 di bawah rencana</span></div></div>
      ${sub('MVP 2 · Mode switch · Issue note + pilihan · Stepper · Kode')}
      <div class="ds-grid ds-grid-2"><div class="stack"><div class="seg seg-block" role="group" aria-label="Contoh mode"><button aria-pressed="false">Formulir</button><button aria-pressed="true">Tulis atau tempel</button></div>
          <div class="issue-note">${I('alert', 'class="ic-sm"')}<div class="grow"><span>Rp10 atau Rp10.000?</span><div class="pills u-mt-1"><button class="pill">Pakai Rp10</button><button class="pill">Pakai Rp10.000</button></div></div></div></div>
        <div class="stack"><ol class="stepper"><li class="done"><span class="num">1</span>Sumber</li><li aria-current="step"><span class="num">2</span>Kolom</li><li><span class="num">3</span>Periksa</li></ol>
          <pre class="code-block">| nama | jumlah | satuan | harga | total |\n| Telur | 2 | kg | 28000 | 56000 |</pre><p class="t-body-sm u-m-0">Inline: <code>teh 10k</code></p>
          <div class="row u-gap-2">${P.mvp2.priceBadge({ amount: 1000, prev: 25000, prevDate: '2026-11-12' })}${P.mvp2.priceBadge({ amount: -2000, prev: 28000, prevDate: '2026-11-20' }, 1)}${P.mvp2.priceBadge({ amount: 500, prev: 6400, prevDate: '2026-11-02' })}<span class="help">Badge harga (hover/fokus untuk detail)</span></div></div></div>`;

    const organisms = `
      ${sub('Tabel')}
      <div class="table-wrap"><table class="data"><thead><tr><th>Minggu</th><th class="r">Target</th><th class="r">Realisasi</th><th>Status</th></tr></thead><tbody>
        <tr><td>16–22 Nov<span class="sub">7 hari</span></td><td class="r">Rp443.334</td><td class="r">Rp610.000</td><td><span class="badge badge-warn">${I('alert')}Di atas target</span></td></tr>
        <tr class="is-current"><td>23–29 Nov<span class="sub">7 hari</span></td><td class="r">Rp297.500</td><td class="r">Rp185.000</td><td><span class="badge badge-ok">Berjalan</span></td></tr>
        <tr><td>30 Nov<span class="sub">1 hari</span></td><td class="r">Rp42.500</td><td class="r">—</td><td><span class="badge badge-info">Akan datang</span></td></tr></tbody>
        <tfoot><tr><td>Total</td><td class="r">Rp783.334</td><td class="r">Rp795.000</td><td></td></tr></tfoot></table></div>
      ${sub('Empty state · Toast')}
      <div class="ds-grid ds-grid-2"><div class="card">${P.screens.__empty('inbox', 'Belum ada transaksi', 'Catat pengeluaran pertamamu.', `<button class="btn btn-primary">${I('plus')}Catat pengeluaran</button>`)}</div>
        <div class="ds-toast-host"><div class="toast" role="status" style="position:static;transform:none">Tersimpan · Rp28.000<button>Batalkan</button></div></div></div>
      ${sub('MVP 2 · Kartu Telegram (S-16) · Bubble bot (S-20, hanya prototipe)')}
      <div class="ds-grid ds-grid-2"><div class="card stack-md"><div class="card-head"><h2>Telegram</h2></div><div class="tg-code"><div class="qr-placeholder" role="img" aria-label="Contoh QR">${I('link')}<span class="xs">QR</span></div><span class="help">Berlaku 10 menit</span></div></div>
        <div class="chat-log"><div class="bubble bubble-me">teh 10k</div><div class="bubble bubble-bot"><strong>Tercatat</strong> · <strong>Rp10.000</strong><div class="bubble-actions"><button class="btn btn-secondary btn-sm">Batalkan</button></div></div></div></div>
      ${sub('MVP 3 · Kartu temuan · Daftar centang + tanda kali · Kartu hari (S-05, S-23, S-25)')}
      <div class="ds-grid ds-grid-2"><div class="stack u-gap-2"><article class="insight-card" aria-label="Contoh temuan"><div class="grow"><h3 class="t-label u-m-0">${I('info', 'class="ic-sm"')} Belanja Dapur naik</h3><p class="small u-m-0 u-mt-1">Rp1.200.000, 30% di atas biasanya.</p><p class="small muted u-m-0">Cek rencana belanja bulanan.</p></div><button class="btn btn-ghost btn-sm">Sembunyikan</button></article>
        <div class="day-card is-today"><div class="row between"><strong>Rabu <span class="muted xs">25 Nov</span></strong><span class="num small">Rp45.000</span></div><div class="kv"><dt>Makan siang</dt><dd>Sayur asem (4 porsi)</dd></div></div></div>
        <ul class="tick-list card"><li><label><input type="checkbox"> <span>Jagung 4 pcs</span></label><span class="num small">±Rp12.000</span></li><li class="done"><label><input type="checkbox" checked> <span>Telur 0,25 kg</span></label><span class="num small">Rp7.000</span></li>
          <li><span class="grow">Le Mineral <span class="muted xs">Rp75.000 (3)</span></span><span class="times" aria-label="1 dari 3 dibeli">✅❌❌</span></li><li><span class="grow">Pemasukan</span><span class="num small income">+Rp7.500.000</span></li></ul></div>
      ${sub('Kartu (lihat Ringkasan untuk organisme lengkap: kartu minggu, kartu laju, sheet form, top bar, sidebar, bottom nav)')}
      <a class="btn btn-secondary" href="#/overview">Buka Ringkasan</a>`;

    return `<div class="app"><div class="main">
      <header class="topbar">${P.logoMark(32)}<div class="topbar-title"><h1>Design system Lumbung</h1><span class="sub">Token v${esc(P.tokens?.meta?.version || '')} · core → semantic → component · atoms → molecules → organisms</span></div>
        <a class="btn btn-secondary btn-sm" href="#/overview">Ke aplikasi</a></header>
      <main class="content ds" id="content"><div class="content-inner">
        <div class="pills">${nav}</div>
        ${sec('foundations', 'Foundations', 'Nilai dari design/tokens/tokens.json. Ganti tema di toolbar untuk melihat nilai gelap.', foundations)}
        ${sec('atoms', 'Atoms', 'Bagian terkecil. Semua kontrol form berbagi token component.control.', atoms)}
        ${sec('molecules', 'Molecules', 'Gabungan atom dengan satu tujuan.', molecules)}
        ${sec('organisms', 'Organisms', 'Bagian halaman yang berdiri sendiri.', organisms)}
      </div></main></div></div>`;
  };
})(window);
