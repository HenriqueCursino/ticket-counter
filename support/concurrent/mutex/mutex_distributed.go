package mutex

import (
	"errors"
	"github.com/google/uuid"
	"log"
	"math/rand"
	"strings"
	support2 "ticket-counter/support"
	"ticket-counter/support/db"
	"time"
)

const (
	LOCK_KEYSPACE_PREFIX = "lock"
)

func getLockKey(key string) string {
	return strings.Join([]string{LOCK_KEYSPACE_PREFIX, key}, "-")
}

type Mutex interface {
	Lock() error
	Release() error
}

type mutex struct {
	key         string
	lockId      string
	redisClient db.RedisClient
	expire      time.Duration
	waiting     time.Duration
	drift       time.Duration
	maxTries    int
}

func (l *mutex) Lock() error {
	newUUID, err := uuid.NewUUID()
	if err != nil {
		return err
	}
	l.lockId = newUUID.String()
	key := l.key
	for i := 0; i < l.maxTries; i++ {
		if res, err := l.redisClient.SetNX(getLockKey(key), newUUID.String(), l.expire); err != nil {
			log.Printf("error trying to get lock for key: %s", key)
			return err
		} else {
			if !res {
				log.Printf("could not aquire lock for key %s: tries: %d max tries: %d", key, i, l.maxTries)

				p := time.Duration(time.Duration(rand.Int63n(1000)).Milliseconds() * l.drift.Milliseconds())

				time.Sleep(l.waiting + p)
				continue
			} else {
				log.Printf("log aquired for key: %s", key)
				return nil
			}
		}

	}
	log.Printf("error trying to acquire lock for key %s: reach max tries: lock has been already taken", key)
	return errors.New("error trying to acquire lock")
}

func (l *mutex) Release() error {

	if l.redisClient.Exists(getLockKey(l.key)) {
		value, err := l.redisClient.Get(getLockKey(l.key))
		if err != nil {
			log.Printf("error reading lock key")
			return err
		} else if value == l.lockId {
			log.Printf("deleting value for key %s and lock id: %s", l.key, l.lockId)
			errDel := l.redisClient.Delete(getLockKey(l.key))
			if errDel != nil {
				log.Printf("error removing locv for key: %s: %s", l.key, errDel.Error())
				return errDel
			}
			log.Printf("lock released for key %s and lock id %s", l.key, l.lockId)
			return nil
		} else {
			log.Printf("trying to release %s with a diferent lock id %s: just moving on", value, l.lockId)
			return nil
		}
	} else {
		log.Printf("lock was already released for key %s", l.key)
		return nil
	}
}

func NewMutex(key string) Mutex {
	return New(key)
}

func createDefaultMutex(key string) *mutex {
	return &mutex{
		key:         key,
		redisClient: support2.NewRedisClient(),
		expire:      30 * time.Millisecond,
		drift:       100,
		waiting:     100 * time.Millisecond,
		maxTries:    3000,
	}
}

func New(key string, options ...Option) Mutex {
	m := createDefaultMutex(key)
	for _, v := range options {
		v.Apply(m)
	}
	return m
}
