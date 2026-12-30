package main

import (
	"fmt"
	"strconv"
	"sync"
)

type UserManager struct {
	mu    sync.RWMutex
	users map[int]string
}

func (u *UserManager) Set(id int, name string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.users[id] = name

}

func (u *UserManager) Get(id int) (string, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	name, ok := u.users[id]
	return name, ok

}

func (u *UserManager) Delete(id int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.users, id)

}
func (u *UserManager) Len() int {
    u.mu.RLock()
    defer u.mu.RUnlock()
    return len(u.users)
}
func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int]string),
	}
}
func main() {
	var wg sync.WaitGroup
	m := NewUserManager()

	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			m.Set(i, "name"+strconv.Itoa(i))
		}(i)

	}
	wg.Wait()

	for i := 1; i <= 10; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()
			name, ok := m.Get(i)
			if ok {
				fmt.Println(i, name)
			}
		}(i)

	}
	wg.Wait()

	m.Delete(1)

	fmt.Println(m.Len())

}
