// Package chat holds the bot's message catalogue (SRS-CHT-013, UX spec MVP 2 §3.4 S-20):
// every text the bot sends, in Bahasa Indonesia, in one place. Pure.
package chat

// Bot replies of M9.2 (no linked users yet).
const (
	// NotLinked answers any message from an unlinked Telegram user (SRS-CHN-008).
	NotLinked = "Hubungkan dulu akun Telegram kamu: buka Lumbung → Profil → Hubungkan Telegram."
	// PrivateOnly answers a message in a group or channel (SRS-CHN-007).
	PrivateOnly = "Lumbung hanya bisa dipakai di chat pribadi."
)
