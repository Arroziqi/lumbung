// Package domain builds notification messages. Templates are Bahasa Indonesia and hold
// no secret other than the action link (SRS-NTF-002).
package domain

import (
	"fmt"
	"strings"
	"time"
)

// Message is one email.
type Message struct {
	To      string
	Subject string
	Body    string // text/plain; charset=utf-8
}

// ResetLink returns {web}/reset-password#t=<token>: the token travels in the fragment so
// it never reaches server logs or Referer headers (SRS-AUTH-012).
func ResetLink(webBaseURL, token string) string {
	return strings.TrimRight(webBaseURL, "/") + "/reset-password#t=" + token
}

// PasswordReset is the reset email (US-022). expires is shown in loc (WIB by default).
func PasswordReset(to, fullName, link string, expires time.Time, loc *time.Location) Message {
	name := strings.TrimSpace(fullName)
	if name == "" {
		name = "kamu"
	}
	body := fmt.Sprintf(`Halo %s,

Kami menerima permintaan untuk mengatur ulang kata sandi akun Lumbung kamu.
Buka tautan berikut untuk membuat kata sandi baru:

%s

Tautan berlaku 60 menit (sampai %s) dan hanya bisa dipakai sekali.
Setelah kata sandi diganti, semua perangkat akan keluar otomatis.

Jika kamu tidak meminta ini, abaikan email ini. Kata sandi kamu tidak berubah.

Salam,
Lumbung
`, name, link, expires.In(loc).Format("02/01/2006 15:04 MST"))
	return Message{To: to, Subject: "Atur ulang kata sandi Lumbung", Body: body}
}

// Invitation is the email of an email invitation (US-005, SRS-NTF-002). It holds the
// invitation link and nothing else secret; expires is shown in loc (WIB by default).
func Invitation(to, inviterName, householdName, link string, expires time.Time, loc *time.Location) Message {
	inviter := strings.TrimSpace(inviterName)
	if inviter == "" {
		inviter = "Seseorang"
	}
	body := fmt.Sprintf(`Halo,

%s mengundangmu bergabung ke rumah tangga "%s" di Lumbung, aplikasi untuk
mencatat dan memantau pengeluaran rumah tangga bersama.

Buka tautan berikut untuk bergabung:

%s

Tautan berlaku sampai %s dan hanya bisa dipakai sekali, oleh akun dengan
alamat email ini. Belum punya akun? Kamu bisa mendaftar dari tautan tersebut.

Jika kamu tidak mengenal pengundang, abaikan email ini.

Salam,
Lumbung
`, inviter, householdName, link, expires.In(loc).Format("02/01/2006 15:04 MST"))
	return Message{To: to, Subject: fmt.Sprintf("Undangan bergabung ke %s di Lumbung", householdName), Body: body}
}
