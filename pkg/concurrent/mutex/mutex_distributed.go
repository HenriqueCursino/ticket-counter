package mutex

import (
	"errors"
	"github.com/google/uuid"
	"log"
	"strings"
	"ticket-counter/config"
	"ticket-counter/pkg/support"
	"time"
)

const (
	LOCK_KEYSPACE_PREFIX = "lock"
)

func getLockKey(key string) string {
	return strings.Join([]string{LOCK_KEYSPACE_PREFIX, key}, "-")
}

type Mutex interface {
	Lock(key string) (string, error)
	Release(key, lockId string) error
}

type mutex struct {
	redisClient support.RedisClient
	expire      time.Duration
	waiting     time.Duration
	drift       time.Duration
	maxTries    int
}

func (l *mutex) Lock(key string) (string, error) {
	newUUID, err := uuid.NewUUID()
	if err != nil {
		return "nil", err
	}

	for i := 0; i < l.maxTries; i++ {
		if res, err := l.redisClient.SetNX(getLockKey(key), newUUID.String(), l.expire); err != nil {
			log.Printf("error trying to get lock for key: %s", key)
			return "nil", err
		} else {
			if !res {
				log.Printf("could not aquire lock for key %s: tries: %d max tries: %d", key, i, l.maxTries)

				time.Sleep(l.waiting)
				continue
			} else {
				log.Printf("log aquired for key: %s", key)
				return newUUID.String(), nil
			}
		}

	}
	log.Printf("error trying to acquire lock for key %s: reach max tries: lock has been already taken", key)
	return "nil", errors.New("error trying to acquire lock")
}

func (l *mutex) Release(key, lockId string) error {

	if l.redisClient.Exists(getLockKey(key)) {
		value, err := l.redisClient.Get(getLockKey(key))
		if err != nil {
			log.Printf("error reading lock key")
			return err
		} else if value == lockId {
			log.Printf("deleting value for key %s and lock id: %s", key, lockId)
			errDel := l.redisClient.Delete(getLockKey(key))
			if errDel != nil {
				log.Printf("error removing locv for key: %s: %s", key, errDel.Error())
				return errDel
			}
			log.Printf("lock released for key %s and lock id %s", key, lockId)
			return nil
		} else {
			log.Printf("trying to release %s with a diferent lock id %s: just moving on", value, lockId)
			return nil
		}
	} else {
		log.Printf("lock was already released for key %s", key)
		return nil
	}
}

func NewMutex() Mutex {
	return New()
}

func createDefaultMutex() *mutex {
	return &mutex{
		redisClient: config.NewRedisClient(),
		expire:      100 * time.Millisecond,
		drift:       1.0,
		waiting:     30 * time.Millisecond,
		maxTries:    10,
	}
}

func New(options ...Option) Mutex {
	m := createDefaultMutex()
	for _, v := range options {
		v.Apply(m)
	}

	return m
}
