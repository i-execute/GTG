package bootstrap

import "sync"

const (
	minPooledBufferBytes = 1 << 7
	maxPooledBufferBytes = 1 << 21
	maxPooledBuffers     = 128
)

var bufferBuckets [16]struct {
	sync.Mutex
	items [][]byte
}

func bufferClass(size int) int {
	class := 0
	for bound := minPooledBufferBytes; bound < size && class < len(bufferBuckets)-1; bound <<= 1 {
		class++
	}
	return class
}

func borrowBytes(size int) []byte {
	if size <= 0 {
		return nil
	}
	if size > maxPooledBufferBytes {
		return make([]byte, size)
	}
	class := bufferClass(size)
	bucket := &bufferBuckets[class]
	bucket.Lock()
	if count := len(bucket.items); count > 0 {
		buffer := bucket.items[count-1]
		bucket.items = bucket.items[:count-1]
		bucket.Unlock()
		return buffer[:size]
	}
	bucket.Unlock()
	return make([]byte, size, minPooledBufferBytes<<class)
}

func releaseBytes(buffer []byte) {
	if buffer == nil {
		return
	}
	size := cap(buffer)
	if size < minPooledBufferBytes || size > maxPooledBufferBytes || size&(size-1) != 0 {
		return
	}
	class := bufferClass(size)
	bucket := &bufferBuckets[class]
	clear(buffer[:size])
	bucket.Lock()
	if len(bucket.items) < maxPooledBuffers {
		bucket.items = append(bucket.items, buffer[:size])
	}
	bucket.Unlock()
}
