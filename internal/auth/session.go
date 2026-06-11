package auth

import (
	"net/http"

	"github.com/gorilla/sessions"
)

const SessionName = "otw_session"

const sessionAuthKey = "authenticated"

func NewSessionStore(secret []byte, secure bool) sessions.Store {
	store := sessions.NewCookieStore(secret)
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   int((24 * 7) * 60 * 60),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	return store
}

func Login(store sessions.Store, r *http.Request, w http.ResponseWriter) error {
	session, _ := store.Get(r, SessionName)
	session.Values[sessionAuthKey] = true
	return session.Save(r, w)
}

func Logout(store sessions.Store, r *http.Request, w http.ResponseWriter) error {
	session, _ := store.Get(r, SessionName)
	session.Values[sessionAuthKey] = false
	session.Options.MaxAge = -1
	return session.Save(r, w)
}

func IsAuthenticated(store sessions.Store, r *http.Request) bool {
	session, _ := store.Get(r, SessionName)
	v, _ := session.Values[sessionAuthKey].(bool)
	return v
}

func AddFlash(store sessions.Store, r *http.Request, w http.ResponseWriter, message string) error {
	session, _ := store.Get(r, SessionName)
	session.AddFlash(message)
	return session.Save(r, w)
}

func PopFlashes(store sessions.Store, r *http.Request, w http.ResponseWriter) []string {
	session, _ := store.Get(r, SessionName)
	flashes := session.Flashes()
	if len(flashes) > 0 {
		session.Save(r, w)
	}
	messages := make([]string, 0, len(flashes))
	for _, f := range flashes {
		if s, ok := f.(string); ok {
			messages = append(messages, s)
		}
	}
	return messages
}
