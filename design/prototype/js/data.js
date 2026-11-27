/* Mock data for the prototype. "Today" is fixed so numbers are reproducible. */
(function (root) {
  'use strict';
  const TODAY = '2026-11-25';

  const users = {
    ani: { id: 'ani', name: 'Ani Lestari', email: 'ani@mail.com', photo: 'assets/avatars/ani.svg' },
    budi: { id: 'budi', name: 'Budi Santoso', email: 'budi@mail.com', photo: null },
  };

  const categories = [
    { id: 'makan-minum', name: 'Makan & Minum', icon: 'utensils', isDefault: true },
    { id: 'belanja-dapur', name: 'Belanja Dapur', icon: 'basket', isDefault: true },
    { id: 'transportasi', name: 'Transportasi', icon: 'bus', isDefault: true },
    { id: 'kebutuhan-rumah', name: 'Kebutuhan Rumah', icon: 'home', isDefault: true },
    { id: 'tagihan-utilitas', name: 'Tagihan & Utilitas', icon: 'receipt', isDefault: true },
    { id: 'kesehatan', name: 'Kesehatan', icon: 'heart', isDefault: true },
    { id: 'hiburan', name: 'Hiburan', icon: 'gamepad', isDefault: true },
    { id: 'belanja', name: 'Belanja', icon: 'bag', isDefault: true },
    { id: 'lainnya', name: 'Lainnya', icon: 'more', isDefault: true },
    { id: 'jajan-anak', name: 'Jajan Anak', icon: 'more', isDefault: false, color: 'lainnya', archived: true },
  ];

  // item: [name, qty, unit, basis('unit'|'total'), price]
  const raw = [
    // October 2026 (closed month, ends over budget)
    ['2026-10-02', 'belanja-dapur', 'Belanja pasar', 'ani', [['Belanja pasar mingguan', '1', 'kali', 'total', 250000]]],
    ['2026-10-04', 'tagihan-utilitas', 'Token listrik', 'ani', [['Token listrik', '1', 'pcs', 'unit', 150000]]],
    ['2026-10-06', 'belanja-dapur', 'Belanja bulanan', 'ani', [['Belanja bulanan supermarket', '1', 'kali', 'total', 380000]]],
    ['2026-10-09', 'transportasi', 'Bensin', 'budi', [['Pertalite', '10', 'liter', 'unit', 10000]]],
    ['2026-10-13', 'makan-minum', 'Makan di luar', 'budi', [['Makan malam keluarga', '1', 'kali', 'total', 220000]]],
    ['2026-10-15', 'belanja-dapur', 'Belanja pasar', 'ani', [['Belanja pasar mingguan', '1', 'kali', 'total', 180000]]],
    ['2026-10-20', 'kesehatan', 'Vitamin', 'ani', [['Vitamin C', '1', 'botol', 'unit', 90000]]],
    ['2026-10-22', 'belanja-dapur', 'Belanja pasar', 'ani', [['Belanja pasar mingguan', '1', 'kali', 'total', 210000]]],
    ['2026-10-24', 'hiburan', 'Rekreasi', 'budi', [['Tiket kebun binatang', '3', 'tiket', 'unit', 50000]]],
    ['2026-10-27', 'belanja-dapur', 'Belanja pasar', 'ani', [['Belanja pasar mingguan', '1', 'kali', 'total', 160000]]],
    ['2026-10-30', 'tagihan-utilitas', 'Internet', 'ani', [['Internet rumah', '1', 'bulan', 'unit', 300000]]],
    // November 2026
    ['2026-11-01', 'makan-minum', 'Bakso', 'budi', [['Bakso', '2', 'porsi', 'unit', 25000]]],
    ['2026-11-02', 'belanja-dapur', 'Belanja pasar', 'ani', [
      ['Beras', '5', 'kg', 'unit', 14000], ['Ayam', '1', 'kg', 'total', 38000], ['Telur', '1', 'kg', 'unit', 28000],
      ['Bayam', '2', 'ikat', 'unit', 5000], ['Tahu', '10', 'pcs', 'total', 15000], ['Bawang merah', '0,25', 'kg', 'unit', 40000],
      ['Minyak goreng', '1', 'liter', 'unit', 15000]]],
    ['2026-11-03', 'transportasi', 'Bensin', 'budi', [['Pertalite', '5', 'liter', 'unit', 10000]]],
    ['2026-11-04', 'tagihan-utilitas', 'Token listrik', 'ani', [['Token listrik', '1', 'pcs', 'unit', 150000]]],
    ['2026-11-06', 'makan-minum', 'Kopi', 'budi', [['Kopi susu', '2', 'gelas', 'unit', 17000]]],
    ['2026-11-07', 'kebutuhan-rumah', 'Sabun & deterjen', 'ani', [['Deterjen', '1', 'pcs', 'unit', 32000], ['Sabun mandi', '4', 'pcs', 'total', 28000]]],
    ['2026-11-09', 'belanja-dapur', 'Belanja sayur', 'ani', [
      ['Ikan kembung', '0,5', 'kg', 'total', 30000], ['Tempe', '3', 'pcs', 'total', 10000], ['Sayur sop', '1', 'bungkus', 'unit', 8000],
      ['Cabai rawit', '0,125', 'kg', 'unit', 60000], ['Tomat', '0,5', 'kg', 'unit', 16000], ['Gula', '1', 'kg', 'unit', 18000],
      ['Garam', '1', 'bungkus', 'unit', 3500], ['Kecap', '1', 'botol', 'unit', 10000]]],
    ['2026-11-10', 'kesehatan', 'Obat flu', 'ani', [['Obat flu', '1', 'pcs', 'unit', 45000]]],
    ['2026-11-12', 'makan-minum', 'Makan siang', 'budi', [['Nasi padang', '4', 'porsi', 'total', 120000]]],
    ['2026-11-13', 'transportasi', 'Ojek online', 'budi', [['Ojek online', '1', 'kali', 'total', 35000]]],
    ['2026-11-14', 'hiburan', 'Bioskop', 'budi', [['Tiket bioskop', '2', 'tiket', 'unit', 50000]]],
    ['2026-11-15', 'kebutuhan-rumah', 'Galon', 'ani', [['Air galon', '1', 'galon', 'unit', 25000]]],
    ['2026-11-15', 'tagihan-utilitas', 'Pulsa', 'ani', [['Pulsa & data', '1', 'pcs', 'unit', 100000]]],
    ['2026-11-16', 'belanja-dapur', 'Belanja bulanan', 'ani', [
      ['Beras', '5', 'kg', 'unit', 14000], ['Minyak goreng', '2', 'liter', 'unit', 16000], ['Gula', '1', 'kg', 'unit', 18000],
      ['Kopi bubuk', '1', 'pcs', 'unit', 25000], ['Susu UHT', '6', 'kotak', 'unit', 6500], ['Mie instan', '10', 'pcs', 'unit', 3100],
      ['Telur', '2', 'kg', 'unit', 27500], ['Teh celup', '1', 'kotak', 'unit', 8000], ['Sabun cuci piring', '1', 'pcs', 'unit', 15000],
      ['Kerupuk', '1', 'bungkus', 'unit', 17000]]],
    ['2026-11-18', 'transportasi', 'Bensin', 'budi', [['Pertalite', '5', 'liter', 'unit', 10000]]],
    ['2026-11-19', 'lainnya', 'Jajan anak', 'ani', [['Jajan anak', '1', 'kali', 'total', 40000]]],
    ['2026-11-20', 'belanja', 'Baju anak', 'ani', [['Baju anak', '2', 'pcs', 'unit', 75000]]],
    ['2026-11-22', 'makan-minum', 'Sate', 'budi', [['Sate ayam', '2', 'porsi', 'unit', 30000]]],
    ['2026-11-23', 'makan-minum', null, 'budi', [['Teh', '1', 'pcs', 'total', 10000]]],
    ['2026-11-23', 'kebutuhan-rumah', 'Laundry', 'ani', [['Laundry kiloan', '4', 'kg', 'unit', 7000]]],
    ['2026-11-24', 'belanja-dapur', 'Belanja pasar', 'ani', [
      ['Ayam', '0,5', 'kg', 'total', 24000], ['Telur', '1', 'kg', 'unit', 28000], ['Teh', '1', 'pcs', 'unit', 10000], ['Minyak', '1', 'liter', 'unit', 18000]]],
    ['2026-11-24', 'transportasi', null, 'budi', [['Parkir', '1', 'kali', 'total', 5000]]],
    ['2026-11-25', 'kebutuhan-rumah', null, 'ani', [['Gas elpiji 3 kg', '1', 'tabung', 'unit', 22000]]],
    ['2026-11-25', 'makan-minum', 'Bakso', 'budi', [['Bakso', '2', 'porsi', 'unit', 20000]]],
  ];

  let seq = 0;
  function buildTx([date, categoryId, description, by, items], i) {
    seq++;
    const its = items.map(([name, qty, unit, basis, price], idx) => {
      const q = P.parseQty(qty);
      const { unitPrice, subtotal } = P.computeItem(q, basis, price);
      return { position: idx + 1, name, qtyMilli: q, unit, basis, unitPrice, subtotal };
    });
    return {
      id: 't' + seq, date, categoryId, description, notes: null, createdBy: by, items: its,
      total: its.reduce((a, it) => a + it.subtotal, 0), version: 1, createdAt: date + 'T0' + (i % 9) + ':00:00Z',
    };
  }

  function seed() {
    users.ani.photo = 'assets/avatars/ani.svg'; users.budi.photo = null;
    seq = 0;
    return {
      today: TODAY,
      me: 'ani',
      household: { id: 'hh1', name: 'Keluarga Ani', timezone: 'Asia/Jakarta' },
      members: [
        { id: 'm1', userId: 'ani', role: 'owner', joinedAt: '2026-09-20' },
        { id: 'm2', userId: 'budi', role: 'member', joinedAt: '2026-09-21' },
      ],
      invitations: [
        { id: 'i1', kind: 'email', email: 'cici@mail.com', status: 'pending', expiresAt: '2026-11-27', createdAt: '2026-11-24' },
        { id: 'i2', kind: 'link', email: null, status: 'pending', expiresAt: '2026-11-26', createdAt: '2026-11-23' },
      ],
      categories: categories.map((c) => ({ ...c })),
      transactions: raw.map(buildTx),
      budgets: [
        { period: '2026-10', amount: 2000000, createdOn: '2026-09-28',
          revisions: [{ n: 1, amount: 2000000, reason: 'Anggaran awal', by: 'ani', at: '2026-09-28' }] },
        { period: '2026-11', amount: 2000000, createdOn: '2026-10-20',
          revisions: [{ n: 1, amount: 2000000, reason: 'Sama seperti bulan lalu', by: 'ani', at: '2026-10-20' }] },
      ],
    };
  }

  root.P = Object.assign(root.P || {}, { seed, users });
})(window);
