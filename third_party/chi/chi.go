package chi

import (
	"net/http"
	"path"
	"strings"
)

type Router interface {
	http.Handler
	Method(method, pattern string, h http.Handler)
	Route(pattern string, fn func(r Router))
}

type Mux struct {
	mux    *http.ServeMux
	prefix string
}

func NewRouter() *Mux {
	return &Mux{mux: http.NewServeMux()}
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

func (m *Mux) Method(method, pattern string, h http.Handler) {
	fullPath := joinPath(m.prefix, pattern)

	m.mux.Handle(fullPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		h.ServeHTTP(w, r)
	}))
}

func (m *Mux) Route(pattern string, fn func(r Router)) {
	fn(&Mux{mux: m.mux, prefix: joinPath(m.prefix, pattern)})
}

func joinPath(base, sub string) string {
	joined := path.Join("/", base, sub)
	if !strings.HasPrefix(joined, "/") {
		joined = "/" + joined
	}
	return joined
}
