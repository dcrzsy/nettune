package core

import (
	"sync"
	"time"
)

// 轻量级内存缓存：用于缓存那些只读且开销较大的探测结果（如公网 IP、WiFi 扫描），
// 避免同一次页面加载里多个接口重复调用外部命令/网络请求。
type ttlCache struct {
	mu    sync.Mutex
	ttl   time.Duration
	items map[string]cacheItem
}

type cacheItem struct {
	val string
	exp time.Time
}

func newTTLCache(ttl time.Duration) *ttlCache {
	return &ttlCache{ttl: ttl, items: map[string]cacheItem{}}
}

func (c *ttlCache) get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.items[key]
	if !ok || time.Now().After(it.exp) {
		return "", false
	}
	return it.val, true
}

// getStale 返回过期值（用于外部请求失败时兜底）
func (c *ttlCache) getStale(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.items[key]
	return it.val, ok
}

func (c *ttlCache) set(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheItem{val: val, exp: time.Now().Add(c.ttl)}
}

var (
	widthCache     = newTTLCache(20 * time.Second)
	publicIPCache  = newTTLCache(90 * time.Second)
	wifiScanCache  = newTTLCache(1200 * time.Millisecond)
	wifiListCache  = newTTLCache(1500 * time.Millisecond)
	routerInfoCache = newTTLCache(30 * time.Second)
)
