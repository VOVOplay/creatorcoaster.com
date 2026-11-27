package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

type AuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	CookieSecret []byte
	SessionTTL   time.Duration
	Secure       bool // true in production (HTTPS)
}

func BuildAuthConfigFromEnv(isProduction bool) AuthConfig {
	config := AuthConfig{
		ClientID:     os.Getenv("DISCORD_CLIENT_ID"),
		ClientSecret: os.Getenv("DISCORD_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("REDIRECT_URL"),
		CookieSecret: []byte(os.Getenv("COOKIE_SECRET")),
		SessionTTL:   7 * 24 * time.Hour,
		Secure:       isProduction,
	}

	return config
}

func New(config AuthConfig) (*Auth, error) {
	if len(config.CookieSecret) < 32 {
		return nil, errors.New("Auth: Cookie secret must be at least 32 bytes")
	}

	if config.SessionTTL == 0 {
		config.SessionTTL = 7 * 24 * time.Hour
	}

	return &Auth{
		oauth: &oauth2.Config{
			ClientID:     config.ClientID,
			ClientSecret: config.ClientSecret,
			RedirectURL:  config.RedirectURL,
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://discord.com/api/oauth2/authorize",
				TokenURL: "https://discord.com/api/oauth2/token",
			},
			Scopes: []string{"identify"},
		},
		signer: &tokenSigner{secret: config.CookieSecret, ttl: config.SessionTTL},
		secure: config.Secure,
	}, nil
}

type Auth struct {
	oauth  *oauth2.Config
	signer *tokenSigner
	secure bool
}

const sessionCookie string = "session"
const stateCookie string = "oauth_state"
const nextCookie string = "oauth_next"

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	buf := make([]byte, 16) // cannot be len of 0
	_, err := rand.Read(buf)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	state := base64.RawURLEncoding.EncodeToString(buf)

	a.setCookie(w, stateCookie, state, 600) // valid for 10 minutes
	a.setCookie(w, nextCookie, url.QueryEscape(safeNext(r.URL.Query().Get("next"))), 600)
	http.Redirect(w, r, a.oauth.AuthCodeURL(state), http.StatusTemporaryRedirect)
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	redirectDestination := safeNext(r.URL.Query().Get("next"))

	a.setCookie(w, sessionCookie, "", -1)
	http.Redirect(w, r, redirectDestination, http.StatusSeeOther)
}

func (a *Auth) UserID(r *http.Request) (uint64, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return 0, false
	}
	id, err := a.signer.parse(c.Value, time.Now())
	if err != nil { // invalid
		return 0, false
	}
	return id, true
}

type discordUser struct {
	ID       uint64 `json:"id,string"`
	Username string `json:"username"`
}

func (a *Auth) Callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(stateCookie)
	got := r.URL.Query().Get("state")
	if err != nil || c.Value == "" ||
		subtle.ConstantTimeCompare([]byte(c.Value), []byte(got)) != 1 {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}
	a.setCookie(w, stateCookie, "", -1)

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Login cancelled", http.StatusBadRequest)
		return
	}

	token, err := a.oauth.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "Token exchange failed", http.StatusBadGateway)
		return
	}

	resp, err := a.oauth.Client(r.Context(), token).Get("https://discord.com/api/users/@me")
	if err != nil {
		http.Error(w, "Failed to fetch profile", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "Failed to fetch profile", http.StatusBadGateway)
		return
	}

	var user discordUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		http.Error(w, "Bad profile response", http.StatusBadGateway)
		return
	}

	redirectDestination := readNextPath(r)
	a.setCookie(w, nextCookie, "", -1)

	session := a.signer.issueSession(user.ID, time.Now())
	a.setCookie(w, sessionCookie, session, int(a.signer.ttl.Seconds()))
	http.Redirect(w, r, redirectDestination, http.StatusSeeOther)
}

func readNextPath(request *http.Request) string {
	cookie, err := request.Cookie(nextCookie)
	if err != nil {
		return "/"
	}

	unescapedPath, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return "/"
	}

	return safeNext(unescapedPath)
}

func safeNext(target string) string {
	if target == "/" {
		return target
	}
	if len(target) < 2 || target[0] != '/' || target[1] == '/' || target[1] == '\\' {
		return "/"
	}
	for _, character := range target {
		if character < ' ' || character == 0x7f {
			return "/"
		}
	}
	return target
}

func (a *Auth) setCookie(w http.ResponseWriter, name string, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge, // -1 deletes the cookie
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ---

var ErrInvalidSession = errors.New("Auth: Invalid Session")
var ErrExpiredSession = errors.New("Auth: Expired Session")

// Generates session cookies
type tokenSigner struct {
	secret []byte
	ttl    time.Duration
}

func (s *tokenSigner) issueSession(userID uint64, now time.Time) string {
	payload := fmt.Sprintf("%d|%d", userID, now.Add(s.ttl).Unix())
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return encoded + "." + s.mac(encoded)
}

func (s *tokenSigner) mac(data string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s *tokenSigner) parse(token string, now time.Time) (uint64, error) {
	encoded, sig, ok := strings.Cut(token, ".")
	if !ok {
		return 0, ErrInvalidSession
	}

	if !hmac.Equal([]byte(sig), []byte(s.mac(encoded))) {
		return 0, ErrInvalidSession
	}

	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return 0, ErrInvalidSession
	}

	idStr, expStr, ok := strings.Cut(string(raw), "|")
	if !ok {
		return 0, ErrInvalidSession
	}

	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return 0, ErrInvalidSession
	}
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		return 0, ErrInvalidSession
	}

	if now.Unix() > exp {
		return 0, ErrExpiredSession
	}
	return userID, nil
}
