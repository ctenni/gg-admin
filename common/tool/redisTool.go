package tool

import (
	"fmt"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"log/slog"
	"time"
)

/*
设置string类型数据
*/
func RedisSetString(rdbClient *redis.Redis, key string, val string, exprire int) (err error) {
	if exprire == 0 {
		exprire = 60
	}
	err = rdbClient.Setex(key, val, exprire)
	if err != nil {
		slog.Error("redis set string 失败", key, err.Error())
	}
	return
}

/*
设置 set 类型数据
*/
func RedisSetSet(rdbClient *redis.Redis, key string, vals []string, exprire int) (err error) {
	if exprire == 0 {
		exprire = 60
	}
	//
	addInt, err := rdbClient.Sadd(key, vals)
	slog.Info("redis 存储set数据成功", key, addInt)
	if err != nil {
		slog.Error("redis 存储set数据 失败", key, err.Error())
	}
	//设置set类型数据的过期时间
	err = rdbClient.Expire(key, exprire)
	if err != nil {
		slog.Error("redis 设置set数据过期时间 失败", key, err.Error())
	}
	return
}

// 设置list 类型数据
func RedisSetList(rdbClient *redis.Redis, key string, vals []string, exprire int) (err error) {
	if exprire == 0 {
		exprire = 60
	}
	//设置list类型数据
	rpushInt, err := rdbClient.Rpush(key, vals)
	slog.Info("redis 存储list数据成功", key, rpushInt)
	if err != nil {
		slog.Error("redis 存储list数据 失败", key, err.Error())
	}
	//设置list类型数据的过期时间
	err = rdbClient.Expire(key, exprire)
	if err != nil {
		slog.Error("redis 设置list数据过期时间 失败", key, err.Error())
	}
	return
}
func RedisGetString(rdbClient *redis.Redis, key string) (err error, val string) {
	//get 获取
	//字符串类型数据
	val, err = rdbClient.Get(key)
	if err == redis.Nil {
		slog.Info("", "redis key不存在", key)
	}
	if err != nil {
		slog.Error("redis get string 失败", key, err.Error())
	}
	return
}

/*
获取set类型数据
*/
func RedisGetSet(rdbClient *redis.Redis, key string) (err error, vals []string) {
	//获取set类型数据
	vals, err = rdbClient.Smembers(key)
	if err == redis.Nil {
		slog.Info("", "redis set类型 key不存在", key)
	} else {
		for i, val := range vals {
			slog.Info("", "redis 获取set类型数据", "key", key, i, val)
		}
	}
	return
}

type RedisLock struct {
	client  *redis.Redis
	key     string
	value   string
	timeout time.Duration
}

// NewRedisLock1 创建一个新的 RedisLock 实例
func NewRedisLock(client *redis.Redis, key string, value string, timeout time.Duration) *RedisLock {
	return &RedisLock{
		client:  client,
		key:     key,
		value:   value,
		timeout: timeout,
	}
}

// Acquire 尝试获取锁
func (lock *RedisLock) Acquire() bool {
	rst, err := lock.client.Setnx(lock.key, lock.value)
	if err != nil {
		fmt.Println("Error acquiring lock:", err)
		return false
	}
	return rst
}

// Release 释放锁
func (lock *RedisLock) Release() bool {
	script := `
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	else
		return 0
	end
	`
	rst, err := lock.client.Eval(script, []string{lock.key}, lock.value)
	if err != nil {
		fmt.Println("Error releasing lock:", err)
		return false
	}
	return rst.(int64) == 1
}
