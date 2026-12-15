package registration

import (
	"fmt"
	"net/http"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type HandlerFactory func(platformbootstrap.Route) http.Handler

func Build(routes platformbootstrap.Routes, factory HandlerFactory) (external, internal, combined *http.ServeMux, err error) {
	external, internal, combined = http.NewServeMux(), http.NewServeMux(), http.NewServeMux()
	for _, value := range routes {
		route := value
		handler := factory(route)
		pattern := route.Method + " " + route.Pattern
		if err := register(combined, pattern, handler); err != nil {
			return nil, nil, nil, err
		}
		mux := external
		if route.Exposure == platformbootstrap.Internal {
			mux = internal
		}
		if err := register(mux, pattern, handler); err != nil {
			return nil, nil, nil, err
		}
	}
	return external, internal, combined, nil
}

func register(mux *http.ServeMux, pattern string, handler http.Handler) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("register Gateway route %q: %v", pattern, recovered)
		}
	}()
	mux.Handle(pattern, handler)
	return nil
}
