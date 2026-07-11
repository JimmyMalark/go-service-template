package server

func (s *Server) registerRoutes() {
	s.router.Get("/health", s.handlers.Health)
}
