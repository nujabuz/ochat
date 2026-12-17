package httpserver

type Option func(s *Server)

func SetAppName(name string) Option {
	return func(s *Server) { s.name = name }
}

func SetHost(host string) Option {
	return func(s *Server) { s.host = host }
}

func SetPort(port string) Option {
	return func(s *Server) { s.port = port }
}

func SetTimeout(second int) Option {
	return func(s *Server) { s.timeout = second }
}
