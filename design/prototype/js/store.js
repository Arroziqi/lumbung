/* Prototype state + derived read models (mirrors reporting rules SRS-RPT-*). */
(function (root) {
  'use strict';
  const P = root.P;

  const st = {
    data: P.seed(),
    role: 'owner',          // review toggle: owner (Ani) | member (Budi)
    state: 'normal',        // normal | no-budget | empty | loading | error | waking
    theme: 'light',
    viewport: 'mobile',
    sheet: null,            // { kind, ... }
    toast: null,
    filters: { q: '', category: '', range: 'this-month', from: '', to: '' },
    invitationUrl: null,
  };

  const today = () => st.data.today;
  const meId = () => (st.role === 'owner' ? 'ani' : 'budi');
  const isOwner = () => st.role === 'owner';
  const user = (id) => P.users[id];
  const cat = (id) => st.data.categories.find((c) => c.id === id);
  const catColor = (c) => 'var(--color-category-' + (c.color || c.id) + ')';

  function txs() { return st.state === 'empty' ? [] : st.data.transactions; }
  function actual(from, to) { return txs().filter((t) => t.date >= from && t.date <= to).reduce((a, t) => a + t.total, 0); }
  function canModify(t) { return isOwner() || t.createdBy === meId(); }

  function budget(period) {
    if (st.state === 'empty') return null;
    if (st.state === 'no-budget' && period === P.periodOf(today())) return null;
    return st.data.budgets.find((b) => b.period === period) || null;
  }
  function budgetSegments(period) {
    const b = budget(period);
    if (!b) return null;
    let segs = P.simulate(b, today(), actual);
    // After a budget change or backdated correction the prototype stores a snapshot,
    // so closed/current targets stay frozen (BR-007, BR-011).
    if (b.snapshot) segs = segs.map((s) => ({ ...s, target: b.snapshot[s.start] !== undefined ? b.snapshot[s.start] : s.target }));
    return segs.map((s) => ({ ...s, actual: actual(s.start, s.end > today() ? today() : s.end) }));
  }
  /** Runs a mutation and applies BR-007 future rebalance when needed. */
  function mutate(fn, opts = {}) {
    const period = P.periodOf(today());
    const b = st.data.budgets.find((x) => x.period === period);
    const before = b ? budgetSegments(period) : null;
    fn();
    if (!b || !before) return;
    const cur = before.find((s) => s.status === 'current');
    const backdated = (opts.dates || []).some((d) => d && P.periodOf(d) === period && cur && d < cur.start);
    if (!backdated && !opts.budgetChanged) { b.snapshot = Object.fromEntries(before.map((s) => [s.start, s.target])); return; }
    const next = P.previewChange(before, b.amount, today(), actual);
    b.snapshot = Object.fromEntries(next.map((s) => [s.start, s.target]));
  }

  function week(weekStart) {
    const weekEnd = P.addDays(weekStart, 6);
    const periods = [...new Set([P.periodOf(weekStart), P.periodOf(weekEnd)])];
    const segs = []; let untracked = false;
    periods.forEach((p) => {
      const all = budgetSegments(p);
      if (!all) {
        // part of this week falls into a month without budget
        const first = P.periodFirst(p), last = P.periodLast(p);
        const s = weekStart > first ? weekStart : first, e = weekEnd < last ? weekEnd : last;
        segs.push({ period: p, start: s, end: e, days: P.dayDiff(s, e) + 1, target: null, noBudget: true, actual: actual(s, e) });
        untracked = true; return;
      }
      all.filter((s) => s.weekStart === weekStart).forEach((s) => { segs.push(s); if (s.target === null) untracked = true; });
    });
    const tracked = segs.filter((s) => s.target !== null);
    const target = tracked.length ? tracked.reduce((a, s) => a + s.target, 0) : null;
    const act = actual(weekStart, weekEnd);
    const status = weekEnd < today() ? 'closed' : weekStart <= today() ? 'current' : 'planned';
    return {
      weekStart, weekEnd, segments: segs, target, actual: act, untracked, status,
      difference: target === null ? null : target - act,
      remaining: target === null ? null : Math.max(target - act, 0),
      over: target !== null && act > target,
    };
  }

  function change(cur, prev) {
    return { amount: cur - prev, percent: prev === 0 ? null : Math.round(((cur - prev) / prev) * 1000) / 10 };
  }

  function categoryBreakdown(from, to) {
    const by = {};
    txs().filter((t) => t.date >= from && t.date <= to).forEach((t) => (by[t.categoryId] = (by[t.categoryId] || 0) + t.total));
    const total = Object.values(by).reduce((a, b) => a + b, 0);
    return Object.entries(by).map(([id, amount]) => ({ category: cat(id), amount, percent: total ? Math.round((amount / total) * 1000) / 10 : 0 }))
      .sort((a, b) => b.amount - a.amount);
  }

  function topItems(from, to, limit) {
    const by = {};
    txs().filter((t) => t.date >= from && t.date <= to).forEach((t) => t.items.forEach((it) => {
      const k = it.name.toLowerCase(); by[k] = by[k] || { name: it.name, amount: 0, times: 0 }; by[k].amount += it.subtotal; by[k].times++;
    }));
    return Object.values(by).sort((a, b) => b.amount - a.amount).slice(0, limit);
  }

  function month(period) {
    const first = P.periodFirst(period), last = P.periodLast(period);
    const b = budget(period);
    const act = actual(first, last);
    return {
      period, budget: b ? b.amount : null, actual: act,
      remaining: b ? b.amount - act : null,
      utilization: b && b.amount ? Math.round((act / b.amount) * 1000) / 10 : null,
      over: b ? act > b.amount : false,
    };
  }

  function dashboard() {
    const t = today();
    const ws = P.mondayOf(t);
    const cur = week(ws);
    const prevActual = actual(P.addDays(ws, -7), P.addDays(ws, -1));
    const m = month(P.periodOf(t));
    return {
      asOf: t, month: m, currentWeek: cur, previousWeekActual: prevActual, weekChange: change(cur.actual, prevActual),
      categories: categoryBreakdown(P.periodFirst(P.periodOf(t)), t),
      recent: [...txs()].sort((a, b) => b.date.localeCompare(a.date) || b.createdAt.localeCompare(a.createdAt)).slice(0, 5),
    };
  }

  function weeks(fromMonday, count) {
    const out = [];
    for (let i = 0; i < count; i++) out.push(week(P.addDays(fromMonday, 7 * i)));
    out.forEach((w, i) => (w.change = i ? change(w.actual, out[i - 1].actual) : null));
    return out;
  }

  function txTitle(t) { return t.description || t.items[0].name; }

  // ── Entry suggestions (SRS-TRX-014) ────────────────────────────────
  function itemStats() {
    const by = {};
    [...txs()].sort((a, b) => b.date.localeCompare(a.date)).forEach((t) => t.items.forEach((it) => {
      const k = it.name.toLowerCase();
      const s = (by[k] = by[k] || { name: it.name, count: 0, last: t.date, cats: {}, totals: {} });
      s.count++; s.cats[t.categoryId] = (s.cats[t.categoryId] || 0) + 1; s.totals[it.subtotal] = (s.totals[it.subtotal] || 0) + 1;
    }));
    return Object.values(by);
  }
  const topKey = (o) => Object.entries(o).sort((a, b) => b[1] - a[1])[0]?.[0];
  /** Most frequent item names, optionally filtered by a substring; excludes an exact match. */
  function itemSuggestions(query, limit) {
    const q = (query || '').trim().toLowerCase();
    return itemStats().filter((s) => !q || (s.name.toLowerCase().includes(q) && s.name.toLowerCase() !== q))
      .sort((a, b) => (q ? Number(b.name.toLowerCase().startsWith(q)) - Number(a.name.toLowerCase().startsWith(q)) : 0) || b.count - a.count || b.last.localeCompare(a.last)).slice(0, limit || 5)
      .map((s) => ({ name: s.name, count: s.count, category: topKey(s.cats) }));
  }
  /** Most frequent line totals for an item name (exact, case-insensitive), else across all items. */
  function priceSuggestions(name, limit) {
    const k = (name || '').trim().toLowerCase();
    const stats = itemStats();
    const hit = stats.find((s) => s.name.toLowerCase() === k);
    const totals = {};
    (hit ? [hit] : stats).forEach((s) => Object.entries(s.totals).forEach(([v, n]) => (totals[v] = (totals[v] || 0) + n)));
    return Object.entries(totals).sort((a, b) => b[1] - a[1] || Number(a[0]) - Number(b[0])).slice(0, limit || 3).map(([v]) => Number(v));
  }
  function categoryFor(name) {
    const s = itemStats().find((x) => x.name.toLowerCase() === (name || '').trim().toLowerCase());
    return s ? topKey(s.cats) : null;
  }

  // ── Monthly pace (SRS-RPT-008) ─────────────────────────────────────
  /** Cumulative actual per day up to asOf, and even-pace plan = round(budget × day ÷ daysInMonth). */
  function pace(period, asOf) {
    const first = P.periodFirst(period), last = P.periodLast(period);
    const n = P.dayDiff(first, last) + 1;
    const b = budget(period);
    const end = asOf < last ? asOf : last;
    const days = []; let cum = 0;
    for (let i = 0; i < n; i++) {
      const d = P.addDays(first, i);
      if (d <= end) cum += actual(d, d);
      days.push({ date: d, day: i + 1, cumulative: d <= end ? cum : null, planned: b ? Math.floor((b.amount * (i + 1) * 2 + n) / (2 * n)) : null });
    }
    const today = days.find((x) => x.date === end);
    return { period, days, budget: b ? b.amount : null, asOf: end, daysElapsed: today.day, daysInMonth: n,
      actual: today.cumulative, plannedToDate: today.planned, difference: today.planned === null ? null : today.cumulative - today.planned };
  }

  root.P = Object.assign(P, {
    st, today, meId, isOwner, user, cat, catColor, txs, actual, canModify, budget, budgetSegments, mutate,
    week, weeks, month, dashboard, categoryBreakdown, topItems, change, txTitle,
    itemSuggestions, priceSuggestions, categoryFor, pace,
  });
})(window);
