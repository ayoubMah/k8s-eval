package main

import (
	"errors"
	"sync"
	"time"
)

type FakeDB struct {
	mu        sync.Mutex
	callCount int
	ready     bool
	blocked   bool
	slowQuery bool
}

func NewFakeDB() *FakeDB {
	db := &FakeDB{}
	go func() {
		time.Sleep(10 * time.Second)
		db.mu.Lock()
		db.ready = true
		db.mu.Unlock()
	}()
	return db
}

func (db *FakeDB) IsReady() bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.ready && !db.blocked && !db.slowQuery
}

func (db *FakeDB) IsAlive() bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	return !db.blocked
}

func (db *FakeDB) Query() error {
	db.mu.Lock()

	if !db.ready {
		db.mu.Unlock()
		return errors.New("db not ready")
	}

	if db.blocked {
		db.mu.Unlock()
		time.Sleep(24 * time.Hour)
		return errors.New("db blocked")
	}

	db.callCount++
	count := db.callCount

	if count >= 30 {
		db.blocked = true
		db.mu.Unlock()
		return errors.New("db now blocked")
	}

	// Every 10 calls: slow query
	if count%10 == 0 {
		db.slowQuery = true
		db.mu.Unlock()
		time.Sleep(60 * time.Second)
		db.mu.Lock()
		db.slowQuery = false
		db.mu.Unlock()
		return nil
	}

	db.mu.Unlock()
	return nil
}
