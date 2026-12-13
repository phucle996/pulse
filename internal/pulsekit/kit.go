package pulsekit

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/phucle996/velda-pack/go/velda"
)

const DefaultJWTSecret = "aurora-social-prod-jwt-secret-2026"

func JWTSecret(c *velda.Ctx) []byte {
	if s := strings.TrimSpace(c.Env("JWT_SECRET")); len(s) >= 16 {
		return []byte(s)
	}
	return []byte(DefaultJWTSecret)
}

func HashPassword(salt, password string) string {
	sum := sha256.Sum256([]byte(salt + ":" + password))
	return "sha256$" + salt + "$" + hex.EncodeToString(sum[:])
}

func VerifyPassword(stored, password string) bool {
	if !strings.HasPrefix(stored, "sha256$") {
		return false
	}
	rest := stored[len("sha256$"):]
	sep := strings.IndexByte(rest, '$')
	if sep <= 0 {
		return false
	}
	salt := rest[:sep]
	expected := HashPassword(salt, password)
	return hmac.Equal([]byte(stored), []byte(expected))
}

func IssueJWT(secret []byte, username, role string) string {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := `{"sub":"` + EscapeJSON(username) + `","role":"` + EscapeJSON(role) + `","exp":4102444800}`
	pay := base64.RawURLEncoding.EncodeToString([]byte(claims))
	signing := hdr + "." + pay
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signing))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signing + "." + sig
}

func ResolveUser(c *velda.Ctx) (string, bool) {
	auth := strings.TrimSpace(c.Header("authorization"))
	if len(auth) < 8 || !strings.EqualFold(auth[:7], "bearer ") {
		return "", false
	}
	tok := strings.TrimSpace(auth[7:])
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", false
	}
	signing := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, JWTSecret(c))
	mac.Write([]byte(signing))
	wantSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(wantSig)) {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	sub := ExtractJSONString(string(raw), "sub")
	if sub == "" {
		return "", false
	}
	return strings.ToLower(strings.TrimSpace(sub)), true
}

func B64Param(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func MetaParams(vals ...string) string {
	var b strings.Builder
	for i, v := range vals {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("p")
		b.WriteString(strconv.Itoa(i + 1))
		b.WriteByte(':')
		b.WriteString(v)
	}
	return b.String()
}

func PGQueryPayload(sql string, params ...string) (string, bool) {
	res := velda.ETP("pulse-pg").Query(sql, MetaParams(params...))
	if !res.OK {
		return "", false
	}
	return ExtractJSONString(res.Body, "payload"), true
}

func PGExec(sql string, params ...string) bool {
	return velda.ETP("pulse-pg").Exec(sql, MetaParams(params...)).OK
}

func WriteError(c *velda.Ctx, status int, msg string) {
	c.JSON(status, `{"error":"`+EscapeJSON(msg)+`"}`)
}

func EscapeJSON(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch ch {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if ch < 0x20 {
				b.WriteString(`\u00`)
				const hexDigits = "0123456789abcdef"
				b.WriteByte(hexDigits[ch>>4])
				b.WriteByte(hexDigits[ch&0x0f])
			} else {
				b.WriteByte(ch)
			}
		}
	}
	return b.String()
}

func ExtractJSONString(raw, key string) string {
	quotedKey := `"` + key + `"`
	pos := 0
	for {
		idx := strings.Index(raw[pos:], quotedKey)
		if idx < 0 {
			return ""
		}
		i := pos + idx + len(quotedKey)
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i < len(raw) && raw[i] == ':' {
			i++
			for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
				i++
			}
			if i >= len(raw) || raw[i] != '"' {
				return ""
			}
			i++
			var b strings.Builder
			for i < len(raw) {
				ch := raw[i]
				if ch == '"' {
					return b.String()
				}
				if ch == '\\' && i+1 < len(raw) {
					i++
					switch raw[i] {
					case '"', '\\', '/':
						b.WriteByte(raw[i])
					case 'n':
						b.WriteByte('\n')
					case 'r':
						b.WriteByte('\r')
					case 't':
						b.WriteByte('\t')
					case 'b':
						b.WriteByte('\b')
					case 'f':
						b.WriteByte('\f')
					case 'u':
						if i+4 < len(raw) {
							v, err := strconv.ParseUint(raw[i+1:i+5], 16, 32)
							if err == nil {
								b.WriteRune(rune(v))
							}
							i += 4
						}
					default:
						b.WriteByte(raw[i])
					}
				} else {
					b.WriteByte(ch)
				}
				i++
			}
			return ""
		}
		pos = pos + idx + len(quotedKey)
	}
}

func ClampInt(s string, def, min, max int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func ValidUsername(u string) bool {
	if len(u) < 3 || len(u) > 32 {
		return false
	}
	for i := 0; i < len(u); i++ {
		c := u[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func URLDecode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '+' {
			b.WriteByte(' ')
		} else if s[i] == '%' && i+2 < len(s) {
			v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err == nil {
				b.WriteByte(byte(v))
				i += 2
				continue
			}
			b.WriteByte(s[i])
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
