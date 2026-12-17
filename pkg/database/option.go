package database

type Option func(s *Server)

func SetURL(url string) Option {
	return func(s *Server) { s.url = url }
}

func SetRetries(limits int) Option {
	return func(s *Server) { s.retries = limits }
}

func SetRetryDelay(seconds int) Option {
	return func(s *Server) { s.retryDelay = seconds }
}

func SetOpenConn(open int) Option {
	return func(s *Server) { s.open = open }
}

func SetIdleConn(idle int) Option {
	return func(s *Server) { s.idle = idle }
}

func SetIdleTimeConn(idleTime int) Option {
	return func(s *Server) { s.idletime = idleTime }
}

func SetLifetimeConn(lifetime int) Option {
	return func(s *Server) { s.lifetime = lifetime }
}
