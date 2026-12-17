// Package chat holds the bot's message catalogue (SRS-CHT-013, UX spec MVP 2 §3.4 S-20):
// every text the bot sends, in Bahasa Indonesia, in one place. Pure. Replies are plain
// text (no Telegram parse mode), so names never break the formatting.
package chat

import (
	"fmt"
	"strings"
)

const (
	// NotLinked answers any message from an unlinked Telegram user (SRS-CHN-008).
	NotLinked = "Hubungkan dulu akun Telegram kamu: buka Lumbung → Profil → Hubungkan Telegram."
	// PrivateOnly answers a message in a group or channel (SRS-CHN-007).
	PrivateOnly = "Lumbung hanya bisa dipakai di chat pribadi."
	// LinkInvalid answers /start with an unknown, used or expired code, naming no one
	// (SRS-CHN-004).
	LinkInvalid = "Kode tidak berlaku atau sudah dipakai. Buat kode baru di Lumbung → Profil → Hubungkan Telegram."
	// LinkConflict answers a code used from a Telegram account linked to someone else
	// (SRS-CHN-005).
	LinkConflict = "Akun Telegram ini sudah terhubung ke akun Lumbung lain. Kirim /putus dulu kalau mau menghubungkannya ke akun lain."
	// LinkLimited answers the 11th /start with a code in an hour (BR-028).
	LinkLimited = "Terlalu sering mencoba. Coba lagi nanti."
	// Unlinked confirms /putus (SRS-CHN-006).
	Unlinked = "Akun Telegram kamu sudah diputus dari Lumbung."
	// NotUnderstood answers text with nothing to record.
	NotUnderstood = "Belum paham. Coba kirim mis. teh 10k atau teh 10k, gula 15k. Ketik /bantuan untuk contoh lain."
	// TooLong answers entry text over 8 000 characters (SRS-PRS-004).
	TooLong = "Pesannya terlalu panjang (maks. 8.000 karakter). Kirim dalam beberapa pesan."
	// Discarded edits a draft question after Buang (AC-029-4).
	Discarded = "🗑️ Dibuang. Tidak ada yang dicatat."
	// Expired answers a fix of a draft asked over 24 hours ago (SRS-DRF-006, AC-029-5).
	Expired = "Draf ini sudah kedaluwarsa (lebih dari 24 jam). Kirim ulang pesannya ya."
	// AlreadyCancelled answers a second Batalkan or batal (SRS-CHT-005, AC-030-2).
	AlreadyCancelled = "Sudah dibatalkan."
	// Refused answers a member cancelling someone else's transaction (SRS-TRX-010, AC-030-4).
	Refused = "Kamu hanya bisa mengubah catatanmu sendiri. Pemilik rumah tangga bisa mengubah catatan siapa pun."
	// NothingToFix answers a cancel or correction without a target.
	NothingToFix = "Belum ada catatan dari chat untuk diubah. Balas pesan Lumbung yang mau diubah."
	// LastItemEntry answers removing the last item of a recorded transaction (AC-031-5).
	LastItemEntry = "Itu barang terakhir. Balas batal untuk membatalkan catatan ini."
	// Deleted answers a correction of a transaction deleted meanwhile (e.g. on the web).
	Deleted = "Catatan ini sudah dihapus."
	// UpdateFailed answers a correction the ledger refused.
	UpdateFailed = "Belum bisa diubah. Coba lagi sebentar, atau ubah di aplikasi Lumbung."
	// TooFast answers the first message over 30 per minute (SRS-CHT-011, S-20).
	TooFast = "Terlalu cepat, tunggu sebentar ya."
	// Media answers a photo, voice note, sticker or other file (SRS-CHT-008, S-20).
	Media = "Aku bisa baca teks dan foto struk atau bukti bayar. Suara, stiker, video dan file lain belum bisa: kirim teksnya, mis. teh 10k."
	// PhotoUnread answers a photo in which no amount could be read (BR-039 rule 8d,
	// SRS-PHO-006): the member writes it instead.
	PhotoUnread = "Belum ada nominal yang terbaca dari foto ini. Tulis saja, mis. bensin 50k, atau kirim foto yang lebih jelas dan tegak."
	// PhotoBadImage answers an image that cannot be read at all (not JPEG, PNG or WebP,
	// over 1 MB, or undecodable; SRS-PHO-001).
	PhotoBadImage = "Foto ini tidak bisa dibuka. Kirim sebagai foto biasa (bukan file), atau tulis saja, mis. bensin 50k."
	// PhotoUnavailable answers a photo while the photo reader is off or failing
	// (SRS-PHO-004): nothing was recorded.
	PhotoUnavailable = "Pembaca foto sedang tidak aktif, jadi foto ini belum dicatat. Tulis saja, mis. bensin 50k, atau coba lagi nanti."
	// ImportFile answers a CSV or XLSX document (SRS-CHT-008).
	ImportFile = "File CSV atau Excel bisa diimpor lewat aplikasi: buka Lumbung → Transaksi → Impor."
	// Help answers /bantuan (SRS-CHT-014).
	Help = "Cara pakai Lumbung di Telegram:\n" +
		"• Catat: teh 10k · teh 10k, gula 15k · bakso 25k kemarin · kopi 18k #makan\n" +
		"• Tempel struk atau tabel juga bisa.\n" +
		"• Foto: kirim foto struk atau bukti transfer/QRIS, beri keterangan mis. bensin.\n" +
		"• Pemasukan: +5jt gaji · +500k #usaha\n" +
		"• Batalkan: tekan Batalkan, atau balas batal.\n" +
		"• Ubah (balas pesan Lumbung, atau langsung untuk catatan terakhir): harga teh 12k · kategori jajan · tanggal kemarin · tambah es batu 5k · hapus teh · ganti teh jadi teh botol\n" +
		"• Tanya: sisa minggu ini · hari ini habis berapa · bulan ini habis berapa · kategori bulan ini · transaksi terakhir · sisa uang\n" +
		"• /putus memutus akun Telegram dari Lumbung."
	// Stale answers a button that no longer applies (a closed or changed draft).
	Stale = "Pilihan ini sudah tidak berlaku."
	// LastItem answers removing the last item of a draft (BR-025).
	LastItem = "Itu barang terakhir. Tekan Buang atau balas batal untuk membuang draf ini."
	// FixUnreadable answers a correction that reads as nothing.
	FixUnreadable = "Perbaikan belum bisa dibaca. Contoh: harga teh 12k, kategori jajan, tanggal kemarin."
	// RecordFailed answers a draft the ledger refused (e.g. an archived category).
	RecordFailed = "Belum bisa dicatat. Periksa kategori dan jumlahnya, lalu kirim ulang."
)

// Buttons of chat replies (S-20).
const (
	ButtonCancel  = "Batalkan"
	ButtonDiscard = "Buang"
	ButtonIncome  = "Pemasukan"
	ButtonExpense = "Pengeluaran"
)

// Income by chat (BR-036).
const (
	// IncomeFutureDate answers income dated after today (SRS-TRX-003).
	IncomeFutureDate = "Tanggal pemasukan tidak boleh setelah hari ini. Kirim ulang dengan tanggal yang benar."
	// NoIncomeCategory answers income when the household has no active income category.
	NoIncomeCategory = "Belum ada kategori pemasukan yang aktif. Tambahkan di Pengaturan › Kategori › Pemasukan."
	// IncomeItemCommand answers an item command on an income (BR-036 rule 3).
	IncomeItemCommand = "Pemasukan tidak punya barang. Yang bisa diubah: harga 5jt, kategori gaji, tanggal kemarin, atau batal."
)

// WhichItem asks which item a price belongs to (BR-025, AC-031-2).
func WhichItem(names []string) string {
	return "Harga barang yang mana? " + strings.Join(names, ", ") + ". Balas mis. harga " + names[0] + " 12k."
}

// ItemNotFound answers a correction naming an item the draft does not have.
func ItemNotFound(name string) string {
	return fmt.Sprintf("Barang \"%s\" tidak ada di draf ini.", name)
}

// Cancelled replaces the recorded reply after Batalkan or batal (S-20).
func Cancelled(summary string) string { return "↩️ Dibatalkan: " + summary }

// Linked confirms a link (SRS-CHN-004, UX spec S-20 "Linked").
func Linked(household, name string) string {
	return fmt.Sprintf("Terhubung ke %s sebagai %s. Coba kirim teh 10k.", household, name)
}

// Welcome answers /start from a linked user.
func Welcome(household, name string) string {
	return fmt.Sprintf("Halo %s! Kamu terhubung ke %s. Coba kirim teh 10k.", name, household)
}

// NoHousehold answers a linked user without a household (SRS-CHN-009, AC-025-3).
func NoHousehold(name, onboardingURL string) string {
	return fmt.Sprintf("Halo %s, kamu belum punya rumah tangga di Lumbung. Buat atau gabung dulu: %s", name, onboardingURL)
}
