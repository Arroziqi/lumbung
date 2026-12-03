// Package chat holds the bot's message catalogue (SRS-CHT-013, UX spec MVP 2 §3.4 S-20):
// every text the bot sends, in Bahasa Indonesia, in one place. Pure. Replies are plain
// text (no Telegram parse mode), so names never break the formatting.
package chat

import "fmt"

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
	// ChatSoon answers a linked user's message until recording by chat ships (M9.4).
	ChatSoon = "Pesan diterima. Mencatat lewat chat segera hadir; sementara catat lewat aplikasi Lumbung."
)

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
