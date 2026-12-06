/* MVP 3 interactions (UX spec MVP 3). Loaded after app-mvp2.js. Prototype only. */
(function () {
  'use strict';
  const P = window.P, st = P.st, m3 = st.m3;
  const frame = document.getElementById('frame');
  const rerender = () => window.dispatchEvent(new Event('p:render'));
  const toast = (msg) => { st.toast = { msg }; rerender(); setTimeout(() => { if (st.toast && st.toast.msg === msg) { st.toast = null; rerender(); } }, 4000); };

  frame.addEventListener('click', (e) => {
    const el = e.target.closest('[data-action]'); if (!el) return;
    const a = el.dataset.action, v = el.dataset.v;
    switch (a) {
      case 'm3-dismiss': m3.dismissed[v] = true; toast('Temuan disembunyikan untuk periode ini'); break;
      case 'm3-type': if (st.sheet) { st.sheet.type = v; rerender(); } break;
      case 'm3-period-cancel': m3.pendingDay = null; toast('Perubahan periode dibatalkan'); break;
      case 'm3-recipe': m3.recipeOpen = m3.recipeOpen === v ? null : v; rerender(); break;
      case 'm3-shoptab': m3.shopTab = v; rerender(); break;
      case 'm3-shop-from-menu': m3.shopTab = 'list'; location.hash = '#/kitchen/shopping'; toast('Daftar belanja dibuat dari menu minggu ini'); break;
      case 'm3-add-dish': toast('Pilih resep atau tulis menu bebas (prototipe)'); break;
      case 'm3-skip': m3.list.skipped[v] = !m3.list.skipped[v]; rerender(); break;
      case 'm3-rem': m3.reminders[el.dataset.k] = v === '1'; rerender(); break;
      default:
    }
  });
  frame.addEventListener('change', (e) => {
    const t = e.target;
    if (t.dataset.action === 'm3-tick') { m3.list.ticks[t.dataset.v] = t.checked; rerender(); return; }
    const k = t.dataset.m3; if (!k) return;
    if (k === 'pendingDay') { m3.pendingDay = Number(t.value); rerender(); return; }
    if (k === 'trendCat') { m3.trendCat = t.value; rerender(); return; }
    if (k === 'menuTime') { m3.reminders.menuTime = t.value; rerender(); return; }
    if (st.sheet) st.sheet[k] = t.value;
  });
  frame.addEventListener('input', (e) => { const k = e.target.dataset.m3; if (k && st.sheet && /^income/.test(k)) st.sheet[k] = e.target.value; });
  frame.addEventListener('submit', (e) => {
    if (e.target.dataset.action !== 'm3-income-save') return;
    e.preventDefault(); e.stopImmediatePropagation();
    const sh = st.sheet, amt = P.parseIDR(sh.incomeAmt || '');
    if (!amt || amt <= 0) { sh.incomeErr = 'Isi jumlah pemasukan, mis. 5jt.'; rerender(); return; }
    m3.incomes.push({ id: 'in' + Date.now(), date: sh.incomeDate || sh.date || P.today(), amount: amt, category: sh.incomeCat || m3.incomeCats[0], note: sh.incomeNote || '', by: P.meId() });
    st.sheet = null; toast('Pemasukan tersimpan · +' + P.formatIDR(amt));
  }, true);
})();
