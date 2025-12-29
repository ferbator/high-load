package service

func (s *Service) RedisHealthy() bool {
	return s.Redis.Ping(s.Ctx).Err() == nil
}
