package infra

import (
	"sync"

	"meeting-room/internal/domain"
)

// MemoryLock 进程内互斥锁实现，单实例部署下保证同一会议室的
// 「冲突检测 + 写入」串行化。多实例部署时替换为 Redis 分布式锁实现
// （实现 domain.LockManager 接口即可，无需改动 usecase）。
type MemoryLock struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

// NewMemoryLock 构造内存锁管理器。
func NewMemoryLock() *MemoryLock {
	return &MemoryLock{locks: make(map[string]*sync.Mutex)}
}

// Lock 获取 key 对应的互斥锁，返回释放函数（必须调用，建议 defer）。
func (m *MemoryLock) Lock(key string) domain.ReleaseFunc {
	m.mu.Lock()
	l, ok := m.locks[key]
	if !ok {
		l = &sync.Mutex{}
		m.locks[key] = l
	}
	m.mu.Unlock()

	l.Lock()
	var once sync.Once
	return func() {
		once.Do(l.Unlock)
	}
}
