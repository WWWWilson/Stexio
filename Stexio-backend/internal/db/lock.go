package db

import "time"

//redis同步锁，防止多实例重复扫描
func AcquireIndexerLock() bool {
	ok, _ := Redis.SetNX(
		Ctx,
		"stexio:lock:indexer",
		1,
		10*time.Second,
	).Result()
	return ok
}

func ReleaseIndexerLock() {
	Redis.Del(Ctx, "stexio:lock:indexer")
}